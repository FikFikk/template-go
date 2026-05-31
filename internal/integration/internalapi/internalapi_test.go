package internalapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGetProductSuccess memastikan header API key & parsing response benar.
func TestGetProductSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Api-Key"); got != "partner-key" {
			t.Errorf("X-Api-Key salah: %q", got)
		}
		if r.URL.Path != "/products/42" {
			t.Errorf("path salah: %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Product{ID: "42", Name: "Kopi", Price: 25000})
	}))
	defer srv.Close()

	client, err := New(Config{APIKey: "partner-key", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}

	p, err := client.GetProduct(context.Background(), "42")
	if err != nil {
		t.Fatalf("GetProduct error: %v", err)
	}
	if p == nil || p.Name != "Kopi" || p.Price != 25000 {
		t.Errorf("produk tidak sesuai: %+v", p)
	}
}

// TestGetProductNotFound memastikan 404 dikembalikan sebagai (nil, nil).
func TestGetProductNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client, _ := New(Config{APIKey: "k", BaseURL: srv.URL})
	p, err := client.GetProduct(context.Background(), "999")
	if err != nil {
		t.Fatalf("404 tidak boleh menghasilkan error, dapat: %v", err)
	}
	if p != nil {
		t.Errorf("produk harus nil saat 404, dapat: %+v", p)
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
