// Package molesignal is the client of the MoleSignal HTTP API the plugin
// reads from. Every call carries the datasource's API token; the token never
// leaves the Grafana server.
package molesignal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// maxErrorBody is how much of an error answer is read for its message.
const maxErrorBody = 64 * 1024

// Client calls one MoleSignal deployment as one organization: the one the
// API token belongs to.
type Client struct {
	base      *url.URL
	http      *http.Client
	token     string
	userAgent string
}

// New makes a client of the MoleSignal at baseURL, its external address
// without `/api/v1`.
func New(baseURL string, httpClient *http.Client, token, userAgent string) (*Client, error) {
	base, err := url.Parse(strings.TrimRight(baseURL, "/"))

	if err != nil {
		return nil, fmt.Errorf("parse MoleSignal URL: %w", err)
	}

	return &Client{base: base, http: httpClient, token: token, userAgent: userAgent}, nil
}

// APIError is an answer MoleSignal gave with an error status.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	switch e.Status {
	case http.StatusUnauthorized:
		return "MoleSignal refused the API token (HTTP 401): it is wrong, revoked or expired"
	case http.StatusForbidden:
		return fmt.Sprintf("MoleSignal refused the request (HTTP 403): %s", e.text())
	default:
		return fmt.Sprintf("MoleSignal answered HTTP %d: %s", e.Status, e.text())
	}
}

func (e *APIError) text() string {
	if e.Message != "" {
		return e.Message
	}

	if e.Code != "" {
		return e.Code
	}

	return http.StatusText(e.Status)
}

// IsNotFound says whether err is MoleSignal's 404.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound
}

// StatusOf is the HTTP status of an API error, or 0 for any other error.
func StatusOf(err error) int {
	var apiErr *APIError

	if errors.As(err, &apiErr) {
		return apiErr.Status
	}

	return 0
}

func (c *Client) get(ctx context.Context, path string, params url.Values, out any) error {
	return c.do(ctx, http.MethodGet, path, params, nil, out)
}

func (c *Client) post(ctx context.Context, path string, params url.Values, body, out any) error {
	return c.do(ctx, http.MethodPost, path, params, body, out)
}

func (c *Client) do(ctx context.Context, method, path string, params url.Values, body, out any) error {
	target := *c.base
	target.Path = strings.TrimRight(target.Path, "/") + "/api/v1" + path
	target.RawQuery = params.Encode()

	var reader io.Reader

	if body != nil {
		encoded, err := json.Marshal(body)

		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}

		reader = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, target.String(), reader)

	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.token)
	// A query answers in the request: Grafana waits for it and cannot follow a job.
	request.Header.Set("Prefer", "respond-sync")

	if c.userAgent != "" {
		request.Header.Set("User-Agent", c.userAgent)
	}

	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)

	if err != nil {
		return fmt.Errorf("reach MoleSignal: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode >= http.StatusBadRequest {
		return readError(response)
	}

	if response.StatusCode == http.StatusAccepted {
		return &APIError{
			Status:  response.StatusCode,
			Message: "MoleSignal turned the query into a search job; narrow the time range",
		}
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, response.Body)
		return nil
	}

	if err := json.NewDecoder(response.Body).Decode(out); err != nil {
		return fmt.Errorf("read MoleSignal answer: %w", err)
	}

	return nil
}

// readError reads `{"error": "<code>", "message": "..."}`, or the plain text
// a malformed request is answered with.
func readError(response *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))
	apiErr := &APIError{Status: response.StatusCode}

	var body struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}

	if json.Unmarshal(raw, &body) == nil && (body.Error != "" || body.Message != "") {
		apiErr.Code = body.Error
		apiErr.Message = body.Message
	} else {
		apiErr.Message = strings.TrimSpace(string(raw))
	}

	return apiErr
}
