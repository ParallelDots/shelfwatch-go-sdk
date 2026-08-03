package shelfwatch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.shelfwatch.io"
	DefaultTimeout = 60 * time.Second

	// Refresh OAuth tokens this many seconds before expires_in.
	tokenSkew = 60 * time.Second
)

// Options configures a ShelfWatch client.
// Provide either APIKey or both ClientID and ClientSecret.
type Options struct {
	APIKey       string
	ClientID     string
	ClientSecret string
	ProjectID    string
	BaseURL      string
	Timeout      time.Duration
	// HTTPClient is used for requests when set. Prefer this or Transport for tests.
	HTTPClient *http.Client
	// Transport is applied to a new http.Client when HTTPClient is nil.
	Transport http.RoundTripper
}

// Client is the synchronous client for ShelfWatch APIs v2.
//
// Authenticate with either an API key or OAuth client credentials.
// Credentials are project-scoped (create them in Console → Integrations).
type Client struct {
	ProjectID string
	BaseURL   string

	apiKey       string
	clientID     string
	clientSecret string
	http         *http.Client

	mu             sync.Mutex
	accessToken    string
	tokenExpiresAt time.Time

	Visits  *VisitsResource
	MDM     *MDMResource
	Reports *ReportsResource
}

// New creates a ShelfWatch client.
func New(opts Options) (*Client, error) {
	hasKey := opts.APIKey != ""
	hasOAuth := opts.ClientID != "" || opts.ClientSecret != ""
	if hasKey && hasOAuth {
		return nil, newValidation("Provide either api_key or client_id/client_secret, not both")
	}
	if hasOAuth && (opts.ClientID == "" || opts.ClientSecret == "") {
		return nil, newValidation("Both client_id and client_secret are required")
	}
	if !hasKey && !hasOAuth {
		return nil, newValidation("Provide api_key or client_id and client_secret")
	}

	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
		if opts.Transport != nil {
			httpClient.Transport = opts.Transport
		}
	}

	c := &Client{
		ProjectID:    opts.ProjectID,
		BaseURL:      baseURL,
		apiKey:       opts.APIKey,
		clientID:     opts.ClientID,
		clientSecret: opts.ClientSecret,
		http:         httpClient,
	}
	c.Visits = &VisitsResource{client: c}
	c.MDM = &MDMResource{client: c}
	c.Reports = &ReportsResource{client: c}
	return c, nil
}

// Close is a no-op provided for symmetry with other language SDKs.
func (c *Client) Close() error {
	c.http.CloseIdleConnections()
	return nil
}

func (c *Client) project(projectID string) (string, error) {
	value := projectID
	if value == "" {
		value = c.ProjectID
	}
	if value == "" {
		return "", newValidation(
			"project_id is required (pass it to ShelfWatch(...) or to this method)",
		)
	}
	return value, nil
}

func (c *Client) ensureToken(ctx context.Context) (string, error) {
	if c.apiKey != "" {
		return c.apiKey, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if c.accessToken != "" && now.Before(c.tokenExpiresAt.Add(-tokenSkew)) {
		return c.accessToken, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.clientSecret)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/v2/oauth/token",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "shelfwatch-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	payload, err := readJSONObject(resp)
	if err != nil {
		return "", err
	}

	token, _ := payload["access_token"].(string)
	if token == "" {
		return "", &AuthenticationError{
			Message:    "OAuth token response missing access_token",
			StatusCode: resp.StatusCode,
			Body:       payload,
		}
	}

	expiresIn := 3600
	switch v := payload["expires_in"].(type) {
	case float64:
		expiresIn = int(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			expiresIn = int(n)
		}
	case string:
		if n, err := parseInt(v); err == nil {
			expiresIn = n
		}
	}

	c.accessToken = token
	c.tokenExpiresAt = now.Add(time.Duration(expiresIn) * time.Second)
	return token, nil
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// Request sends an authenticated request and returns the JSON body as a map.
func (c *Client) Request(ctx context.Context, method, path string, params url.Values) (map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	token, err := c.ensureToken(ctx)
	if err != nil {
		return nil, err
	}

	u := c.BaseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "shelfwatch-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	return readJSONObject(resp)
}

// Health calls GET /health (no auth).
func (c *Client) Health(ctx context.Context) (map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/health", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "shelfwatch-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	return readJSONObject(resp)
}
