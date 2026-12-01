package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeEndpoint struct {
	mu          sync.Mutex
	tokens      map[string]bool
	issued      int
	credentials int
	regions     int
	ttlHeaders  []string
	expiresIn   time.Duration
	keyID       string
	revokeAfter int
	status      int
	body        string
}

func newFakeEndpoint() *fakeEndpoint {
	return &fakeEndpoint{tokens: map[string]bool{}, expiresIn: time.Hour, keyID: "AKmachine"}
}

func (f *fakeEndpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == tokenPath {
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		f.issued++
		f.ttlHeaders = append(f.ttlHeaders, r.Header.Get(tokenTTLHeader))
		token := "token-" + string(rune('a'+f.issued))
		f.tokens[token] = true
		_, _ = w.Write([]byte(token))
		return
	}
	if !f.tokens[r.Header.Get(tokenHeader)] {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if f.status != 0 {
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.body))
		return
	}
	switch r.URL.Path {
	case credentialsPath:
		w.Header().Set("Content-Type", "application/json")
		f.credentials++
		if f.revokeAfter > 0 && f.credentials == f.revokeAfter {
			f.tokens = map[string]bool{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"accessKeyId":     f.keyID,
			"secretAccessKey": "SKmachine",
			"region":          "region-one",
			"expiresAt":       time.Now().Add(f.expiresIn).UTC().Format(time.RFC3339),
		})
	case regionPath:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		f.regions++
		_, _ = w.Write([]byte("region-one\n"))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeEndpoint) counts() (int, int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.issued, f.credentials, f.regions
}

func TestRetrieveFetchesATokenThenCredentials(t *testing.T) {
	fake := newFakeEndpoint()
	srv := httptest.NewServer(fake)
	defer srv.Close()

	p := NewProvider(WithEndpoint(srv.URL))
	creds, err := p.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKmachine", creds.KeyID)
	assert.Equal(t, "SKmachine", creds.Secret)

	region, err := p.Region(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "region-one", region)

	issued, credentials, regions := fake.counts()
	assert.Equal(t, 1, issued)
	assert.Equal(t, 1, credentials)
	assert.Equal(t, 0, regions)
	assert.Equal(t, []string{"21600"}, fake.ttlHeaders)
}

func TestRetrieveCachesUntilFiveMinutesBeforeExpiry(t *testing.T) {
	fake := newFakeEndpoint()
	srv := httptest.NewServer(fake)
	defer srv.Close()

	p := NewProvider(WithEndpoint(srv.URL))
	for i := 0; i < 3; i++ {
		_, err := p.Retrieve(context.Background())
		require.NoError(t, err)
	}
	_, credentials, _ := fake.counts()
	assert.Equal(t, 1, credentials)
}

func TestRetrieveRefreshesInsideTheLastFiveMinutes(t *testing.T) {
	fake := newFakeEndpoint()
	fake.expiresIn = 4 * time.Minute
	srv := httptest.NewServer(fake)
	defer srv.Close()

	p := NewProvider(WithEndpoint(srv.URL))
	for i := 0; i < 3; i++ {
		_, err := p.Retrieve(context.Background())
		require.NoError(t, err)
	}
	issued, credentials, _ := fake.counts()
	assert.Equal(t, 3, credentials)
	assert.Equal(t, 1, issued)
}

func TestRetrieveReturnsRefreshedCredentials(t *testing.T) {
	fake := newFakeEndpoint()
	fake.expiresIn = 4 * time.Minute
	srv := httptest.NewServer(fake)
	defer srv.Close()

	p := NewProvider(WithEndpoint(srv.URL))
	first, err := p.Retrieve(context.Background())
	require.NoError(t, err)
	fake.mu.Lock()
	fake.keyID = "AKrotated"
	fake.mu.Unlock()
	second, err := p.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKmachine", first.KeyID)
	assert.Equal(t, "AKrotated", second.KeyID)
}

func TestUnauthorizedFetchesANewToken(t *testing.T) {
	fake := newFakeEndpoint()
	fake.expiresIn = 4 * time.Minute
	fake.revokeAfter = 1
	srv := httptest.NewServer(fake)
	defer srv.Close()

	p := NewProvider(WithEndpoint(srv.URL))
	_, err := p.Retrieve(context.Background())
	require.NoError(t, err)
	creds, err := p.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKmachine", creds.KeyID)

	issued, credentials, _ := fake.counts()
	assert.Equal(t, 2, issued)
	assert.Equal(t, 2, credentials)
}

func TestRefusalReturnsTheEndpointSentence(t *testing.T) {
	fake := newFakeEndpoint()
	fake.status = http.StatusServiceUnavailable
	fake.body = "This machine has no identity yet\n"
	srv := httptest.NewServer(fake)
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrUnavailable))
	assert.Equal(t, "This machine has no identity yet", err.Error())
}

func TestEndpointWithoutTheTokenPathIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
}

func TestEndpointWithoutTheCredentialsPathIsUnavailable(t *testing.T) {
	fake := newFakeEndpoint()
	fake.status = http.StatusNotFound
	srv := httptest.NewServer(fake)
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
}

func TestNoEndpointFallsThroughFast(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())

	start := time.Now()
	_, err = NewProvider(WithEndpoint("http://" + addr)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestEnvEndpointOverridesTheDefault(t *testing.T) {
	fake := newFakeEndpoint()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	t.Setenv(EnvEndpoint, srv.URL)

	p := NewProvider()
	assert.Equal(t, srv.URL, p.endpoint)
	_, err := p.Retrieve(context.Background())
	require.NoError(t, err)
}

func TestDefaultEndpoint(t *testing.T) {
	t.Setenv(EnvEndpoint, "")
	assert.Equal(t, "http://169.254.169.254", NewProvider().endpoint)
}

func TestDisabled(t *testing.T) {
	t.Setenv(EnvDisabled, "true")
	assert.True(t, Disabled())
	t.Setenv(EnvDisabled, "false")
	assert.False(t, Disabled())
	t.Setenv(EnvDisabled, "")
	assert.False(t, Disabled())
}

func TestACatchAllServerIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>Sign in to the network</body></html>"))
	}))
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
}

func TestACatchAllServerAnsweringJSONWithoutCredentialsIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
}

func TestAnHTMLErrorPageIsUnavailable(t *testing.T) {
	fake := newFakeEndpoint()
	fake.status = http.StatusServiceUnavailable
	fake.body = "<html><body>Service Unavailable</body></html>"
	srv := httptest.NewServer(fake)
	defer srv.Close()

	_, err := NewProvider(WithEndpoint(srv.URL)).Retrieve(context.Background())
	assert.ErrorIs(t, err, ErrUnavailable)
}
