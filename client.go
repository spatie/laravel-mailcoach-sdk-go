// Package mailcoach works with the Mailcoach API in plain Go and Laravel Go.
package mailcoach

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

var (
	ErrMissingToken      = errors.New("mailcoach: API token is required")
	ErrInvalidToken      = errors.New("mailcoach: API token contains invalid header characters")
	ErrInvalidEndpoint   = errors.New("mailcoach: endpoint must be an HTTP(S) URL without credentials, query or fragment")
	ErrInvalidTimeout    = errors.New("mailcoach: timeout must be positive")
	ErrInvalidIdentifier = errors.New("mailcoach: identifier must be a nonempty path segment")
	ErrUnsafeURL         = errors.New("mailcoach: URL must stay inside the configured API origin and path")
)

// Client is safe for concurrent use. Configure it before making requests.
// It never follows redirects or automatically retries rejected requests.
type Client struct {
	base  *url.URL
	token string
	http  *http.Client
}

// Option changes a client's transport or timeout at construction.
type Option func(*Client)

// WithHTTPClient uses a copy of client, retaining its transport and timeout.
// Redirects remain disabled. A nil client keeps the default.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			copy := *client
			c.http = &copy
		}
	}
}

// WithTimeout sets the total request timeout, including reading the response.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.http.Timeout = timeout }
}

// New validates configuration without making a request. An endpoint may be the
// installation URL or its /api URL. Requests default to a 30-second timeout.
func New(token, endpoint string, options ...Option) (*Client, error) {
	if strings.TrimSpace(token) == "" {
		return nil, ErrMissingToken
	}
	if strings.ContainsFunc(token, func(r rune) bool { return unicode.IsControl(r) || r > 126 }) {
		return nil, ErrInvalidToken
	}
	base, err := url.Parse(endpoint)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Hostname() == "" ||
		base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" || base.RawFragment != "" ||
		strings.ContainsAny(base.Path, "\\") {
		return nil, ErrInvalidEndpoint
	}
	for _, part := range strings.Split(base.Path, "/") {
		if part == "." || part == ".." {
			return nil, ErrInvalidEndpoint
		}
	}
	base.Path = strings.TrimRight(base.Path, "/")
	if !strings.HasSuffix(base.Path, "/api") {
		base.Path += "/api"
	}
	base.Path += "/"
	base.RawPath = ""
	c := &Client{base: base, token: token, http: &http.Client{Timeout: 30 * time.Second}}
	for _, option := range options {
		option(c)
	}
	if c.http.Timeout <= 0 {
		return nil, ErrInvalidTimeout
	}
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c, nil
}

// Endpoint returns the normalized API base URL.
func (c *Client) Endpoint() string { return c.base.String() }

// APIError retains a rejected response. Error deliberately excludes the body,
// which can contain subscriber data. Use errors.As to inspect its fields.
type APIError struct {
	StatusCode int
	RetryAfter string
	Body       []byte
	Message    string
	Errors     map[string][]string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mailcoach: API returned HTTP %d", e.StatusCode)
}

// Request calls a custom API endpoint. Payload is JSON encoded, preserving
// explicit false and null values. A nil result ignores successful response data.
// Otherwise result must be a pointer suitable for JSON decoding.
// Use *jsontext.Value for raw JSON and RequestBytes for non-JSON responses.
func (c *Client) Request(ctx context.Context, method, uri string, payload, result any) error {
	data, err := c.RequestBytes(ctx, method, uri, payload)
	if err != nil {
		return err
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("mailcoach: decode response: %w", err)
	}
	return nil
}

// RequestBytes returns the successful body without decoding it.
func (c *Client) RequestBytes(ctx context.Context, method, uri string, payload any) ([]byte, error) {
	u, err := c.apiURL(uri)
	if err != nil {
		return nil, err
	}
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("mailcoach: encode payload: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "spatie-mailcoach-sdk-go/0.1.0")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mailcoach: request: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("mailcoach: read response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: res.StatusCode, RetryAfter: res.Header.Get("Retry-After"), Body: data}
		var details struct {
			Message string              `json:"message"`
			Errors  map[string][]string `json:"errors"`
		}
		if json.Unmarshal(data, &details) == nil {
			apiErr.Message, apiErr.Errors = details.Message, details.Errors
		}
		return nil, apiErr
	}
	return data, nil
}

func (c *Client) apiURL(uri string) (*url.URL, error) {
	ref, err := url.Parse(uri)
	if err != nil {
		return nil, ErrUnsafeURL
	}
	u := c.base.ResolveReference(ref)
	if !strings.EqualFold(u.Scheme, c.base.Scheme) || !strings.EqualFold(u.Host, c.base.Host) || u.User != nil ||
		u.Fragment != "" || !strings.HasPrefix(u.Path, c.base.Path) || strings.Contains(u.Path, "\\") {
		return nil, ErrUnsafeURL
	}
	// Reject encoded traversal too, since reverse proxies can decode paths again.
	path := u.EscapedPath()
	for {
		decoded, err := url.PathUnescape(path)
		if err != nil {
			return nil, ErrUnsafeURL
		}
		if strings.Contains(decoded, "\\") {
			return nil, ErrUnsafeURL
		}
		for _, part := range strings.Split(decoded, "/") {
			if part == "." || part == ".." {
				return nil, ErrUnsafeURL
			}
		}
		if decoded == path {
			break
		}
		path = decoded
	}
	return u, nil
}

func resourcePath(parts ...string) (string, error) {
	for _, part := range parts {
		if strings.TrimSpace(part) == "" || part == "." || part == ".." || strings.ContainsAny(part, "/\\%") {
			return "", ErrInvalidIdentifier
		}
	}
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/"), nil
}

func resource[T any](ctx context.Context, c *Client, method string, payload any, parts ...string) (T, error) {
	var envelope struct {
		Data *T `json:"data"`
	}
	path, err := resourcePath(parts...)
	if err != nil {
		var zero T
		return zero, err
	}
	err = c.Request(ctx, method, path, payload, &envelope)
	if err != nil {
		var zero T
		return zero, err
	}
	if envelope.Data == nil {
		var zero T
		return zero, errors.New("mailcoach: response is missing resource data")
	}
	return *envelope.Data, nil
}

func (c *Client) action(ctx context.Context, method string, payload any, parts ...string) error {
	path, err := resourcePath(parts...)
	if err != nil {
		return err
	}
	return c.Request(ctx, method, path, payload, nil)
}
