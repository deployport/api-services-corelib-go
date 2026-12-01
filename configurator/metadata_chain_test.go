package configurator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.deployport.com/api-services-corelib/configurator/metadata"
	sdk "go.deployport.com/specular-runtime/client"
)

func metadataServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/deployport/v1/token":
			_, _ = w.Write([]byte("tok"))
		case "/deployport/v1/credentials":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"accessKeyId":     "AKmachine",
				"secretAccessKey": "SKmachine",
				"region":          "metadata-region",
				"expiresAt":       time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			})
		case "/deployport/v1/region":
			_, _ = w.Write([]byte("metadata-region"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func isolate(t *testing.T, endpoint string) []sdk.Option {
	dir := t.TempDir()
	t.Setenv(EnvAccessKeyID, "")
	t.Setenv(EnvSecretAccessKey, "")
	t.Setenv(EnvRegion, "")
	t.Setenv(EnvProfile, "")
	t.Setenv(metadata.EnvDisabled, "")
	t.Setenv(metadata.EnvEndpoint, endpoint)
	return []sdk.Option{
		WithCredentialsFilePath(filepath.Join(dir, "credentials.yml")),
		WithSettingsFilePath(filepath.Join(dir, "settings.yml")),
	}
}

func load(t *testing.T, base []sdk.Option, extra ...sdk.Option) *Config {
	var c Config
	require.NoError(t, sdk.ApplyOptions(&c, append(base, extra...)...))
	require.NoError(t, c.LoadDefaults())
	return &c
}

func TestMetadataGivesCredentialsAndRegionWhenNothingElseDoes(t *testing.T) {
	srv, _ := metadataServer(t)
	c := load(t, isolate(t, srv.URL))

	require.NotNil(t, c.CredentialsProvider)
	assert.True(t, c.IsComplete())
	assert.Equal(t, "metadata-region", c.Region)
	creds, err := c.credentialsProvider().Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKmachine", creds.KeyID)
}

func TestEnvCredentialsSkipTheMetadataEndpoint(t *testing.T) {
	srv, hits := metadataServer(t)
	base := isolate(t, srv.URL)
	t.Setenv(EnvAccessKeyID, "AKenv")
	t.Setenv(EnvSecretAccessKey, "SKenv")
	c := load(t, base)

	assert.Nil(t, c.CredentialsProvider)
	assert.Equal(t, "AKenv", c.Credentials.KeyID)
	assert.Equal(t, DefaultRegion, c.Region)
	assert.Zero(t, hits.Load())
}

func TestFileCredentialsSkipTheMetadataEndpoint(t *testing.T) {
	srv, hits := metadataServer(t)
	base := isolate(t, srv.URL)
	dir := t.TempDir()
	credsPath := filepath.Join(dir, "credentials.yml")
	require.NoError(t, os.WriteFile(credsPath, []byte(sampleCredentialsYAML), 0o600))
	c := load(t, base, WithCredentialsFilePath(credsPath))

	assert.Nil(t, c.CredentialsProvider)
	assert.Equal(t, "AKcurrent", c.Credentials.KeyID)
	assert.Zero(t, hits.Load())
}

func TestExplicitCredentialsAreUnchanged(t *testing.T) {
	srv, hits := metadataServer(t)
	c := load(t, isolate(t, srv.URL), WithCredentials(signingCreds("AKexplicit", "SKexplicit")), WithRegion("explicit-region"))

	creds, err := c.credentialsProvider().Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKexplicit", creds.KeyID)
	assert.Equal(t, "explicit-region", c.Region)
	assert.Zero(t, hits.Load())
}

func TestExplicitProviderIsUsed(t *testing.T) {
	srv, hits := metadataServer(t)
	p := staticCredentials(signingCreds("AKprovider", "SKprovider"))
	c := load(t, isolate(t, srv.URL), WithCredentialsProvider(p))

	creds, err := c.credentialsProvider().Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKprovider", creds.KeyID)
	assert.Zero(t, hits.Load())
}

func TestEarlierRegionWinsOverMetadata(t *testing.T) {
	srv, _ := metadataServer(t)
	base := isolate(t, srv.URL)
	t.Setenv(EnvRegion, "env-region")
	c := load(t, base)

	require.NotNil(t, c.CredentialsProvider)
	assert.Equal(t, "env-region", c.Region)
}

func TestMetadataDisabledSkipsTheEndpoint(t *testing.T) {
	srv, hits := metadataServer(t)
	base := isolate(t, srv.URL)
	t.Setenv(metadata.EnvDisabled, "true")
	c := load(t, base)

	assert.Nil(t, c.CredentialsProvider)
	assert.False(t, c.IsComplete())
	assert.Equal(t, DefaultRegion, c.Region)
	assert.Zero(t, hits.Load())
}

func TestAnonymousSkipsTheEndpoint(t *testing.T) {
	srv, hits := metadataServer(t)
	c := load(t, isolate(t, srv.URL), WithAnonymous())

	assert.Nil(t, c.CredentialsProvider)
	assert.Zero(t, hits.Load())
}

func TestNoEndpointFallsThroughToDefaultRegion(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	c := load(t, isolate(t, srv.URL))

	assert.Nil(t, c.CredentialsProvider)
	assert.False(t, c.IsComplete())
	assert.Equal(t, DefaultRegion, c.Region)
}

func TestDefaultClientOptionsSignWithMetadata(t *testing.T) {
	srv, hits := metadataServer(t)
	opts, err := DefaultClientOptions(isolate(t, srv.URL)...)
	require.NoError(t, err)
	assert.Len(t, opts, 2)
	assert.NotZero(t, hits.Load())
}
