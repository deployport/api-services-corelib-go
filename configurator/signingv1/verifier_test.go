package signingv1

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	sdk "go.deployport.com/specular-runtime/client"
)

type verifierCase struct {
	req     *http.Request
	op      *sdk.Operation
	date    time.Time
	creds   Credentials
	fetched int
}

func (c *verifierCase) fetch(keyID string) (*Credentials, error) {
	c.fetched++
	if keyID != c.creds.KeyID {
		return nil, nil
	}
	creds := c.creds
	return &creds, nil
}

func (c *verifierCase) verify(serverTime time.Time) error {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	v := NewSignatureVerifier(logger, c.req, c.fetch, "us-west-x", c.op, "hellosvc", "mws", func() time.Time { return serverTime })
	return v.Verify()
}

func newVerifierCase(t *testing.T) *verifierCase {
	date, err := time.Parse(time.RFC3339, "2021-01-01T10:00:00Z")
	require.NoError(t, err)
	pk := sdk.NewPackage(sdk.ModulePathFromTrustedValues("test", "crm"))
	res, err := pk.NewResource("contacts")
	require.NoError(t, err)
	op, err := res.NewOperation("list")
	require.NoError(t, err)
	body := []byte(`{"a":1}`)
	req, err := http.NewRequest(http.MethodPost, "http://example.com/contacts/list", bytes.NewReader(body))
	require.NoError(t, err)
	creds := Credentials{KeyID: "testkeyid1", Secret: "secretkey1"}
	_, err = SignHeaders(slog.New(slog.NewTextHandler(io.Discard, nil)), "mws", "hellosvc", creds, "us-west-x", req, body, op, date)
	require.NoError(t, err)
	return &verifierCase{req: req, op: op, date: date, creds: creds}
}

func (c *verifierCase) replaceAuthorization(t *testing.T, old, new string) {
	h := c.req.Header.Get(AuthorizationHeader)
	require.Contains(t, h, old)
	c.req.Header.Set(AuthorizationHeader, strings.Replace(h, old, new, 1))
}

func TestVerifierAcceptsSignedRequest(t *testing.T) {
	c := newVerifierCase(t)
	require.NoError(t, c.verify(c.date))
	require.Equal(t, 1, c.fetched)
}

func TestVerifierRejectsBeforeFetchingKey(t *testing.T) {
	cases := map[string]func(t *testing.T, c *verifierCase) time.Time{
		"date": func(t *testing.T, c *verifierCase) time.Time {
			return c.date.AddDate(0, 0, 1)
		},
		"region": func(t *testing.T, c *verifierCase) time.Time {
			c.replaceAuthorization(t, "/us-west-x/", "/us-east-x/")
			return c.date
		},
		"service": func(t *testing.T, c *verifierCase) time.Time {
			c.replaceAuthorization(t, "/hellosvc/", "/othersvc/")
			return c.date
		},
		"request code": func(t *testing.T, c *verifierCase) time.Time {
			c.replaceAuthorization(t, "/mws1_request", "/xyz1_request")
			return c.date
		},
		"short signature": func(t *testing.T, c *verifierCase) time.Time {
			h := c.req.Header.Get(AuthorizationHeader)
			i := strings.LastIndex(h, ", ")
			c.req.Header.Set(AuthorizationHeader, h[:i+2]+"Sig")
			return c.date
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := newVerifierCase(t)
			serverTime := mutate(t, c)
			require.NotPanics(t, func() {
				require.Error(t, c.verify(serverTime))
			})
			require.Equal(t, 0, c.fetched)
		})
	}
}

func TestVerifierRejectsUnknownKey(t *testing.T) {
	c := newVerifierCase(t)
	c.replaceAuthorization(t, "Credential=testkeyid1/", "Credential=madeup/")
	require.ErrorContains(t, c.verify(c.date), "unknown or expired access key id")
	require.Equal(t, 1, c.fetched)
}

func TestVerifierNamesTheSchemeItAccepts(t *testing.T) {
	c := newVerifierCase(t)
	c.replaceAuthorization(t, "MWS1-HMAC-SHA256 ", "OLD1-HMAC-SHA256 ")
	require.EqualError(t, c.verify(c.date), "access denied, sign the request with MWS1-HMAC-SHA256")
	require.Equal(t, 0, c.fetched)
}
