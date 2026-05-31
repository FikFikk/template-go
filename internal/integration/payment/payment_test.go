package payment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCreateChargeSuccess memastikan request terkirim & response ter-parse.
func TestCreateChargeSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifikasi header auth Bearer terkirim.
		if got := r.Header.Get("Authorization"); got != "Bearer secret-key" {
			t.Errorf("Authorization salah: %q", got)
		}
		// Verifikasi body terkirim dengan benar.
		var body ChargeRequest
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.OrderID != "ORD-1" || body.Amount != 1000 {
			t.Errorf("body tidak sesuai: %+v", body)
		}
		if body.Currency != "IDR" {
			t.Errorf("currency default harus IDR, dapat %q", body.Currency)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ChargeResponse{
			TransactionID: "TRX-9",
			Status:        "pending",
			PaymentURL:    "https://pay.example/abc",
		})
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "secret-key", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}

	res, err := client.CreateCharge(context.Background(), ChargeRequest{
		OrderID: "ORD-1",
		Amount:  1000,
	})
	if err != nil {
		t.Fatalf("CreateCharge error: %v", err)
	}
	if res.TransactionID != "TRX-9" || res.Status != "pending" {
		t.Errorf("response tidak sesuai: %+v", res)
	}
}

// TestNewValidation memastikan config wajib divalidasi.
func TestNewValidation(t *testing.T) {
	if _, err := New(Config{BaseURL: "https://x"}); err == nil {
		t.Error("harus error bila API key kosong")
	}
	if _, err := New(Config{APIKey: "k"}); err == nil {
		t.Error("harus error bila base URL kosong")
	}
}

// TestCreateChargeInvalidInput memastikan validasi input lokal.
func TestCreateChargeInvalidInput(t *testing.T) {
	client, _ := New(Config{APIKey: "k", BaseURL: "https://x"})
	if _, err := client.CreateCharge(context.Background(), ChargeRequest{Amount: 0}); err == nil {
		t.Error("harus error bila order_id kosong / amount <= 0")
	}
}
