package httpclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestDoJSON_Success memastikan request JSON terkirim & response ter-decode.
func TestDoJSON_Success(t *testing.T) {
	// Mock server meniru service eksternal.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifikasi header default & auth terpasang.
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, ingin application/json", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token-123" {
			t.Errorf("Authorization = %q, ingin Bearer token-123", got)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message":"halo"}`))
	}))
	defer srv.Close()

	client := New(srv.URL, WithBearerToken("token-123"))

	var out struct {
		Message string `json:"message"`
	}
	err := client.DoJSON(context.Background(), http.MethodGet, "/test", nil, &out)
	if err != nil {
		t.Fatalf("DoJSON error tak terduga: %v", err)
	}
	if out.Message != "halo" {
		t.Fatalf("message = %q, ingin halo", out.Message)
	}
}

// TestDoJSON_APIKeyHeader memastikan WithAPIKeyHeader memasang header custom.
func TestDoJSON_APIKeyHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Api-Key"); got != "secret-key" {
			t.Errorf("X-Api-Key = %q, ingin secret-key", got)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := New(srv.URL, WithAPIKeyHeader("X-Api-Key", "secret-key"))
	if err := client.DoJSON(context.Background(), http.MethodGet, "/", nil, nil); err != nil {
		t.Fatalf("DoJSON error tak terduga: %v", err)
	}
}

// TestDoJSON_ErrorStatus memastikan status non-2xx menjadi *APIError.
func TestDoJSON_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid"}`))
	}))
	defer srv.Close()

	client := New(srv.URL)
	err := client.DoJSON(context.Background(), http.MethodGet, "/", nil, nil)
	if err == nil {
		t.Fatal("seharusnya mengembalikan error untuk status 400")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("tipe error = %T, ingin *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, ingin 400", apiErr.StatusCode)
	}
}

// TestDoJSON_SendsBody memastikan request body ter-encode & terkirim.
func TestDoJSON_SendsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
		}
		// Decode body yang dikirim client.
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("gagal decode body: %v", err)
		}
		if body.Name != "fikri" {
			t.Errorf("name = %q, ingin fikri", body.Name)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := New(srv.URL)
	payload := map[string]string{"name": "fikri"}
	if err := client.DoJSON(context.Background(), http.MethodPost, "/", payload, nil); err != nil {
		t.Fatalf("DoJSON error tak terduga: %v", err)
	}
}

// TestDoJSON_Timeout memastikan timeout dihormati.
func TestDoJSON_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Sengaja lambat agar melewati timeout client.
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := New(srv.URL, WithTimeout(10*time.Millisecond))
	err := client.DoJSON(context.Background(), http.MethodGet, "/", nil, nil)
	if err == nil {
		t.Fatal("seharusnya error karena timeout")
	}
}
