// Package useflagly provides a client for the UseFlagly feature-flag API.
// All endpoints are under /validate and use the ValidateBody contract.
package useflagly

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/useflagly/sdk-go/models"
)

// FlaglyError is returned when the server responds with an HTTP error status.
type FlaglyError struct {
	StatusCode int
	Body       string
}

func (e *FlaglyError) Error() string {
	return fmt.Sprintf("useflagly: server error %d: %s", e.StatusCode, e.Body)
}

// IsSubscriptionError returns true when the error is a 403 (plan expired / suspended).
func (e *FlaglyError) IsSubscriptionError() bool { return e.StatusCode == 403 }

// IsUnauthorized returns true when the error is a 401.
func (e *FlaglyError) IsUnauthorized() bool { return e.StatusCode == 401 }

// IsNetworkError returns true when the request failed at the network level (no HTTP response).
func (e *FlaglyError) IsNetworkError() bool { return e.StatusCode == 0 }

// Client is the UseFlagly SDK client.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// Options configures the Client.
type Options struct {
	BaseURL   string
	Token     string
	TimeoutMs int
}

const defaultBaseURL = "https://api.useflagly.com.br"

// New creates a new UseFlagly Client.
func New(opts Options) *Client {
	timeout := 10 * time.Second
	if opts.TimeoutMs > 0 {
		timeout = time.Duration(opts.TimeoutMs) * time.Millisecond
	}
	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   opts.Token,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any, environment string) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("useflagly: marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("useflagly: new request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if environment != "" {
		req.Header.Set("environment", environment)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &FlaglyError{StatusCode: 0, Body: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("useflagly: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, &FlaglyError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	return respBody, nil
}

// HealthCheck calls GET /validate/health.
func (c *Client) HealthCheck(ctx context.Context) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodGet, "/validate/health", nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// ValidateFlag calls POST /validate/flag/:slug.
func (c *Client) ValidateFlag(ctx context.Context, slug string, body models.ValidateBody, environment string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodPost, "/validate/flag/"+url.PathEscape(slug), body, environment)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// GetFlagCache calls GET /validate/flag/:slug.
func (c *Client) GetFlagCache(ctx context.Context, slug string, identifier string) (map[string]any, error) {
	path := "/validate/flag/" + url.PathEscape(slug)
	if identifier != "" {
		path += "?identifier=" + url.QueryEscape(identifier)
	}
	b, err := c.do(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// ValidateFlow calls POST /validate/flow/:slug.
func (c *Client) ValidateFlow(ctx context.Context, slug string, body models.ValidateBody, environment string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodPost, "/validate/flow/"+url.PathEscape(slug), body, environment)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// GetFlowCache calls GET /validate/flow/:slug.
func (c *Client) GetFlowCache(ctx context.Context, slug string, identifier string) (map[string]any, error) {
	path := "/validate/flow/" + url.PathEscape(slug)
	if identifier != "" {
		path += "?identifier=" + url.QueryEscape(identifier)
	}
	b, err := c.do(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// ValidateFlowPart calls POST /validate/flow-part/:slug.
func (c *Client) ValidateFlowPart(ctx context.Context, slug string, body models.ValidateBody, environment string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodPost, "/validate/flow-part/"+url.PathEscape(slug), body, environment)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// GetFlowPartCache calls GET /validate/flow-part/:slug.
func (c *Client) GetFlowPartCache(ctx context.Context, slug string, identifier string) (map[string]any, error) {
	path := "/validate/flow-part/" + url.PathEscape(slug)
	if identifier != "" {
		path += "?identifier=" + url.QueryEscape(identifier)
	}
	b, err := c.do(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// ValidateScenario calls POST /validate/scenario/:slug.
func (c *Client) ValidateScenario(ctx context.Context, slug string, body models.ValidateBody, environment string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodPost, "/validate/scenario/"+url.PathEscape(slug), body, environment)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// GetScenarioCache calls GET /validate/scenario/:slug.
func (c *Client) GetScenarioCache(ctx context.Context, slug string, identifier string) (map[string]any, error) {
	path := "/validate/scenario/" + url.PathEscape(slug)
	if identifier != "" {
		path += "?identifier=" + url.QueryEscape(identifier)
	}
	b, err := c.do(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// Initialize calls POST /validate/initialize.
func (c *Client) Initialize(ctx context.Context, body models.ReceiveMessage, environment string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodPost, "/validate/initialize", body, environment)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, nil
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}

// GetResult calls GET /validate/result/:identifier.
func (c *Client) GetResult(ctx context.Context, identifier string) (map[string]any, error) {
	b, err := c.do(ctx, http.MethodGet, "/validate/result/"+url.PathEscape(identifier), nil, "")
	if err != nil {
		return nil, err
	}
	var result map[string]any
	return result, json.Unmarshal(b, &result)
}
