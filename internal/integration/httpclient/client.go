// Package httpclient menyediakan HTTP client reusable untuk memanggil
// service/API eksternal. Menangani timeout, header autentikasi, encoding
// JSON, dan pembacaan error response secara konsisten.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client adalah pembungkus *http.Client dengan base URL & header default.
type Client struct {
	httpClient *http.Client      // Klien HTTP underlying
	baseURL    string            // Base URL service eksternal
	headers    map[string]string // Header default di setiap request
}

// Option mengonfigurasi Client saat pembuatan (functional options pattern).
type Option func(*Client)

// WithTimeout mengatur timeout total per request.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}

// WithHeader menambahkan satu header default.
func WithHeader(key, value string) Option {
	return func(c *Client) { c.headers[key] = value }
}

// WithBearerToken menambahkan header Authorization: Bearer <token>.
func WithBearerToken(token string) Option {
	return func(c *Client) { c.headers["Authorization"] = "Bearer " + token }
}

// WithAPIKeyHeader menambahkan API key pada header bernama tertentu
// (mis. "X-Api-Key", "api-key") sesuai kebutuhan service tujuan.
func WithAPIKeyHeader(header, key string) Option {
	return func(c *Client) { c.headers[header] = key }
}

// New membuat Client baru. Default timeout 30 detik.
func New(baseURL string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
		headers:    map[string]string{"Content-Type": "application/json"},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// APIError merepresentasikan response non-2xx dari service eksternal.
type APIError struct {
	StatusCode int    // HTTP status code
	Body       string // Body mentah untuk debugging
}

func (e *APIError) Error() string {
	return fmt.Sprintf("service eksternal merespons %d: %s", e.StatusCode, e.Body)
}

// DoJSON mengirim request JSON dan men-decode response JSON ke out.
//
//   - body  : payload yang akan di-encode jadi JSON (boleh nil untuk GET)
//   - out   : pointer tujuan decode response (boleh nil bila tak butuh body)
//
// Mengembalikan *APIError bila status non-2xx.
func (c *Client) DoJSON(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("gagal encode request body: %w", err)
		}
		reqBody = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("gagal membuat request: %w", err)
	}

	// Pasang seluruh header default.
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gagal memanggil service eksternal: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("gagal membaca response: %w", err)
	}

	// Anggap selain 2xx sebagai error.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	// Decode hanya bila pemanggil menyediakan tujuan.
	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("gagal decode response JSON: %w", err)
		}
	}

	return nil
}
