package configurator

import (
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.deployport.com/api-services-corelib/configurator/signingv1"
	sdk "go.deployport.com/specular-runtime/client"
)

func TestSignatureVector(t *testing.T) {
	body := []byte(`{"id":"one"}`)
	req, err := http.NewRequest(http.MethodPost, "http://example.com/api/Machine/Get", nil)
	require.NoError(t, err)
	res, err := sdk.NewPackage(sdk.ModulePathFromTrustedValues("test", "machinery")).NewResource("Machine")
	require.NoError(t, err)
	op, err := res.NewOperation("Get")
	require.NoError(t, err)

	_, err = signingv1.SignHeaders(
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		VendorCode,
		"machinery",
		signingv1.Credentials{KeyID: "testkeyid1", Secret: "secretkey1"},
		"us-east-2",
		req,
		body,
		op,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	)
	require.NoError(t, err)
	require.Equal(t, "20260101T000000Z", req.Header.Get("X-Dp-Date"))
	require.Equal(t, "us-east-2", req.Header.Get("X-Dp-Region"))
	require.Equal(t, "DP1-HMAC-SHA256 Credential=testkeyid1/20260101/us-east-2/machinery/dp1_request, "+
		"SignedHeaders=x-dp-content-sha256;x-dp-date;x-dp-operation;x-dp-region;x-dp-resource;x-dp-service, "+
		"Signature=4b2abd2c4630a6c9a0ade0f037e3a83495ecdc45000cdfab7df2d745fd17dedd", req.Header.Get("Authorization"))
}
