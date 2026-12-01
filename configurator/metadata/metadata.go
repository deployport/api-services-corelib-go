// Package metadata reads a machine's own credentials from the Deployport metadata endpoint.
package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.deployport.com/api-services-corelib/configurator/signingv1"
)

const (
	// DefaultEndpoint is the metadata endpoint address on a machine.
	DefaultEndpoint = "http://169.254.169.254"
	// EnvEndpoint overrides the endpoint address.
	EnvEndpoint = "DEPLOYPORT_METADATA_ENDPOINT"
	// EnvDisabled set to true turns the endpoint off.
	EnvDisabled = "DEPLOYPORT_METADATA_DISABLED"
)

const (
	tokenPath       = "/deployport/v1/token"
	credentialsPath = "/deployport/v1/credentials"
	regionPath      = "/deployport/v1/region"
	tokenTTLHeader  = "X-Deployport-Metadata-Token-TTL-Seconds"
	tokenHeader     = "X-Deployport-Metadata-Token"
	tokenTTL        = 6 * time.Hour
	tokenRenew      = time.Minute
	refreshBefore   = 5 * time.Minute
	connectTimeout  = time.Second
	tokenTimeout    = 2 * time.Second
	requestTimeout  = 30 * time.Second
	maxBody         = 64 << 10
)

// ErrUnavailable means no metadata endpoint answered.
var ErrUnavailable = errors.New("no metadata endpoint answered")

// Disabled reports whether EnvDisabled turns the endpoint off.
func Disabled() bool {
	v, err := strconv.ParseBool(os.Getenv(EnvDisabled))
	return err == nil && v
}

// Option configures a Provider.
type Option func(*Provider)

// WithEndpoint sets the endpoint address.
func WithEndpoint(endpoint string) Option {
	return func(p *Provider) {
		p.endpoint = endpoint
	}
}

// WithHTTPClient sets the HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(p *Provider) {
		p.client = client
	}
}

// Provider fetches and caches the machine's credentials.
type Provider struct {
	endpoint string
	client   *http.Client

	mu           sync.Mutex
	token        string
	tokenExpires time.Time
	creds        signingv1.Credentials
	expires      time.Time
	region       string
}

// NewProvider returns a Provider for DefaultEndpoint, or EnvEndpoint when set.
func NewProvider(opts ...Option) *Provider {
	p := &Provider{endpoint: DefaultEndpoint}
	if v := os.Getenv(EnvEndpoint); v != "" {
		p.endpoint = v
	}
	for _, opt := range opts {
		opt(p)
	}
	p.endpoint = strings.TrimRight(p.endpoint, "/")
	if p.client == nil {
		p.client = &http.Client{
			Transport: &http.Transport{
				Proxy:       nil,
				DialContext: (&net.Dialer{Timeout: connectTimeout}).DialContext,
			},
		}
	}
	return p
}

type credentialsResponse struct {
	AccessKeyID     string    `json:"accessKeyId"`
	SecretAccessKey string    `json:"secretAccessKey"`
	Region          string    `json:"region"`
	ExpiresAt       time.Time `json:"expiresAt"`
}

// Retrieve returns the credentials, refreshing them 5 minutes before they expire.
func (p *Provider) Retrieve(ctx context.Context) (signingv1.Credentials, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.creds.IsEmpty() && time.Until(p.expires) > refreshBefore {
		return p.creds, nil
	}
	if err := p.refresh(ctx); err != nil {
		if !p.creds.IsEmpty() && time.Now().Before(p.expires) {
			return p.creds, nil
		}
		return signingv1.Credentials{}, err
	}
	return p.creds, nil
}

// Region returns the region the machine's credentials belong to.
func (p *Provider) Region(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.region != "" {
		return p.region, nil
	}
	body, contentType, err := p.get(ctx, regionPath)
	if err != nil {
		return "", err
	}
	region := strings.TrimSpace(string(body))
	if !isText(contentType) || region == "" || strings.ContainsAny(region, " \n<") {
		return "", fmt.Errorf("%w: %s answered no region", ErrUnavailable, regionPath)
	}
	p.region = region
	return region, nil
}

func (p *Provider) refresh(ctx context.Context) error {
	body, contentType, err := p.get(ctx, credentialsPath)
	if err != nil {
		return err
	}
	var out credentialsResponse
	if !isJSON(contentType) || json.Unmarshal(body, &out) != nil {
		return fmt.Errorf("%w: %s answered no credentials", ErrUnavailable, credentialsPath)
	}
	creds := signingv1.Credentials{KeyID: out.AccessKeyID, Secret: out.SecretAccessKey}
	if creds.KeyID == "" || creds.Secret == "" || out.ExpiresAt.IsZero() {
		return fmt.Errorf("%w: %s answered no credentials", ErrUnavailable, credentialsPath)
	}
	p.creds = creds
	p.expires = out.ExpiresAt
	if out.Region != "" {
		p.region = out.Region
	}
	return nil
}

func (p *Provider) get(ctx context.Context, path string) ([]byte, string, error) {
	for attempt := 0; attempt < 2; attempt++ {
		token, err := p.ensureToken(ctx)
		if err != nil {
			return nil, "", err
		}
		status, contentType, body, err := p.do(ctx, http.MethodGet, path, tokenHeader, token, requestTimeout)
		if err != nil {
			return nil, "", err
		}
		switch status {
		case http.StatusOK:
			return body, contentType, nil
		case http.StatusUnauthorized:
			p.token = ""
			continue
		}
		if msg := refusal(status, contentType, body); msg != "" {
			return nil, "", errors.New(msg)
		}
		return nil, "", fmt.Errorf("%w: %s answered %d", ErrUnavailable, path, status)
	}
	return nil, "", errors.New("the metadata endpoint refused its own token")
}

// refusal returns the endpoint's one-line refusal, or "" when the answer is not one.
func refusal(status int, contentType string, body []byte) string {
	if status != http.StatusServiceUnavailable || !isText(contentType) {
		return ""
	}
	msg := strings.TrimSpace(string(body))
	if msg == "" || strings.Contains(msg, "\n") || strings.Contains(msg, "<") {
		return ""
	}
	return msg
}

func isJSON(contentType string) bool {
	return strings.HasPrefix(contentType, "application/json")
}

func isText(contentType string) bool {
	return strings.HasPrefix(contentType, "text/plain")
}

func (p *Provider) ensureToken(ctx context.Context) (string, error) {
	if p.token != "" && time.Until(p.tokenExpires) > tokenRenew {
		return p.token, nil
	}
	ttl := strconv.Itoa(int(tokenTTL / time.Second))
	issued := time.Now()
	status, _, body, err := p.do(ctx, http.MethodPut, tokenPath, tokenTTLHeader, ttl, tokenTimeout)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if status != http.StatusOK {
		return "", fmt.Errorf("%w: the token request answered %d", ErrUnavailable, status)
	}
	token := strings.TrimSpace(string(body))
	if token == "" {
		return "", fmt.Errorf("%w: the token request answered no token", ErrUnavailable)
	}
	p.token = token
	p.tokenExpires = issued.Add(tokenTTL)
	return token, nil
}

func (p *Provider) do(ctx context.Context, method, path, header, value string, timeout time.Duration) (int, string, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, p.endpoint+path, nil)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set(header, value)
	res, err := p.client.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return 0, "", nil, err
	}
	return res.StatusCode, res.Header.Get("Content-Type"), body, nil
}
