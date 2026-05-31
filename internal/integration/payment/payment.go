// Package payment adalah contoh integrasi ke payment gateway eksternal
// (mis. Midtrans/Xendit-like) yang memerlukan API key.
package payment

import (
	"context"
	"errors"
	"fmt"

	"template-go/internal/integration/httpclient"
)

// Client membungkus pemanggilan API payment gateway.
type Client struct {
	http *httpclient.Client
}

// Config menampung konfigurasi pembuatan client payment.
type Config struct {
	APIKey  string // Secret/server key dari payment gateway (WAJIB)
	BaseURL string // Base URL API gateway
}

// New membuat client payment dengan API key dari luar.
func New(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("API key payment wajib diisi")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("base URL payment wajib diisi")
	}

	// Banyak gateway memakai Bearer untuk server key.
	client := httpclient.New(
		cfg.BaseURL,
		httpclient.WithBearerToken(cfg.APIKey),
	)
	return &Client{http: client}, nil
}

// ChargeRequest adalah permintaan pembuatan transaksi.
type ChargeRequest struct {
	OrderID  string `json:"order_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// ChargeResponse adalah hasil pembuatan transaksi.
type ChargeResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	PaymentURL    string `json:"payment_url"`
}

// CreateCharge membuat transaksi pembayaran baru di gateway.
func (c *Client) CreateCharge(ctx context.Context, req ChargeRequest) (*ChargeResponse, error) {
	// Validasi minimal sebelum memanggil pihak ketiga.
	if req.OrderID == "" || req.Amount <= 0 {
		return nil, errors.New("order_id wajib & amount harus > 0")
	}
	if req.Currency == "" {
		req.Currency = "IDR"
	}

	var out ChargeResponse
	if err := c.http.DoJSON(ctx, "POST", "/charges", req, &out); err != nil {
		return nil, fmt.Errorf("gagal membuat charge: %w", err)
	}
	return &out, nil
}
