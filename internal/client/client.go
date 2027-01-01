package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jonbaldie/prosie-cli/internal/version"
)

// User represents an authenticated Prosie user account.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ApiError represents an error response from the Prosie API.
// StatusCode is zero for SSE error events, which have no HTTP error status.
type ApiError struct {
	StatusCode       int                 `json:"status_code"`
	ErrorCode        string              `json:"error,omitempty"`
	Message          string              `json:"message,omitempty"`
	Errors           map[string][]string `json:"errors,omitempty"`
	GeneratedContent string              `json:"generated_content,omitempty"`
}

func (e *ApiError) Error() string {
	message := e.message()
	if e.StatusCode == 0 {
		return message
	}
	if message == "" {
		return fmt.Sprintf("API request failed with status code %d", e.StatusCode)
	}
	return fmt.Sprintf("API error (%d): %s", e.StatusCode, message)
}

func (e *ApiError) message() string {
	if e.GeneratedContent != "" {
		return fmt.Sprintf("%s\nGenerated text was not saved. Copy it before retrying.\n%s", e.Message, e.GeneratedContent)
	}
	if e.Message != "" {
		if len(e.Errors) > 0 {
			var details []string
			for field, msgs := range e.Errors {
				details = append(details, fmt.Sprintf("%s: %s", field, strings.Join(msgs, ", ")))
			}
			return fmt.Sprintf("%s (%s)", e.Message, strings.Join(details, "; "))
		}
		return e.Message
	}
	return e.ErrorCode
}

// Client provides authenticated HTTP communication with the Prosie API.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	UserAgent  string
}

// New creates a new API client configured with the given base URL and token.
func New(baseURL, token string, httpClient *http.Client) *Client {
	configured := http.Client{Timeout: 30 * time.Second}
	if httpClient != nil {
		configured = *httpClient
	}
	configured.CheckRedirect = restrictRedirects(configured.CheckRedirect)
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Token:      token,
		HTTPClient: &configured,
		UserAgent:  "prosie-cli/" + version.Version,
	}
}

// forGeneration lets the caller's context bound the entire generation, including
// reading the response body. Keep the normal timeout for other requests on c.
func (c *Client) forGeneration() *Client {
	if c.HTTPClient.Timeout == 0 {
		return c
	}
	httpClient := *c.HTTPClient
	httpClient.Timeout = 0
	generation := *c
	generation.HTTPClient = &httpClient
	return &generation
}

// NewRequest creates an HTTP request targeting the given relative API endpoint.
func (c *Client) NewRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	if body == nil {
		return c.newRequest(ctx, method, path, nil, "")
	}
	buf, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}
	return c.newRequest(ctx, method, path, bytes.NewReader(buf), "application/json")
}

// newRequest creates an HTTP request with the shared API headers and an optional typed body.
func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return nil, err
	}

	if !safeAPIURL(req.URL) {
		return nil, fmt.Errorf("API URL must use HTTPS or loopback HTTP and contain no user information")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	return req, nil
}

// Do sends an HTTP request using the configured client and processes the response.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.HTTPClient.Do(req)
}

// RevokeCurrentToken reports whether the server confirmed revocation.
func RevokeCurrentToken(ctx context.Context, c *Client) bool {
	req, err := c.NewRequest(ctx, http.MethodDelete, "/api/tokens/current", nil)
	if err != nil {
		return false
	}
	direct := *c.HTTPClient
	direct.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := direct.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusNoContent
}

// CheckResponse parses non-2xx HTTP responses into an ApiError.
func CheckResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		return nil
	}

	apiErr := &ApiError{
		StatusCode: resp.StatusCode,
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err == nil && len(bodyBytes) > 0 {
		apiErr.decode(bodyBytes)
	}

	if apiErr.StatusCode == http.StatusUnauthorized && apiErr.Message == "" {
		apiErr.Message = "unauthorized: invalid or missing authentication token"
	}

	return apiErr
}

func (e *ApiError) decode(body []byte) {
	var raw map[string]any
	if json.Unmarshal(body, &raw) != nil {
		e.Message = strings.TrimSpace(string(body))
		return
	}
	e.Message, _ = raw["message"].(string)
	e.ErrorCode, _ = raw["error"].(string)
	e.GeneratedContent, _ = raw["generated_content"].(string)
	if e.Message == "" {
		e.Message, _ = raw["error_description"].(string)
	}
	e.Errors = validationErrors(raw["errors"])
}

func validationErrors(value any) map[string][]string {
	fields, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	errors := make(map[string][]string)
	for field, value := range fields {
		items, _ := value.([]any)
		for _, item := range items {
			if message, ok := item.(string); ok {
				errors[field] = append(errors[field], message)
			}
		}
	}
	return errors
}

// GetUser fetches the authenticated user profile from GET /api/user.
func (c *Client) GetUser(ctx context.Context) (*User, error) {
	bodyBytes, err := c.request(ctx, http.MethodGet, "/api/user", nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(bodyBytes, &user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &user, nil
}
