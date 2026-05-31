// Package internalapi adalah contoh integrasi ke API milik project lain
// dalam ekosistem yang sama (service-to-service) memakai API key.
package internalapi

import (
	"context"
	"errors"
	"fmt"

	"template-go/internal/integration/httpclient"
)

// Client membungkus pemanggilan ke service internal lain.
type Client struct {
	http *httpclient.Client
}

// Config menampung konfigurasi pembuatan client.
type Config struct {
	APIKey  string // API key untuk autentikasi antar-service (WAJIB)
	BaseURL string // Base URL service tujuan (WAJIB)
}

// New membuat client dengan API key dikirim lewat header X-Api-Key,
// konsisten dengan skema autentikasi service ini sendiri.
func New(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("API key partner wajib diisi")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("base URL partner wajib diisi")
	}

	client := httpclient.New(
		cfg.BaseURL,
		httpclient.WithAPIKeyHeader("X-Api-Key", cfg.APIKey),
	)
	return &Client{http: client}, nil
}

// Product adalah contoh resource yang diambil dari service lain.
type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

// GetProduct mengambil detail produk dari service partner.
// Mengembalikan (nil, nil) bila tidak ditemukan (404).
func (c *Client) GetProduct(ctx context.Context, id string) (*Product, error) {
	if id == "" {
		return nil, errors.New("id produk wajib diisi")
	}

	var out Product
	err := c.http.DoJSON(ctx, "GET", "/products/"+id, nil, &out)
	if err != nil {
		// Perlakukan 404 sebagai data tidak ada, bukan error fatal.
		var apiErr *httpclient.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return nil, nil
		}
		return nil, fmt.Errorf("gagal mengambil produk dari partner: %w", err)
	}
	return &out, nil
}
