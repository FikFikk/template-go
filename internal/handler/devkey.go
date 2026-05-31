package handler

import (
	"net/http"
	"time"

	"template-go/internal/apikey"
	"template-go/internal/response"
)

// DevKey menampilkan API key yang valid saat ini. Endpoint ini HANYA
// boleh diaktifkan di environment non-production untuk mempermudah testing.
func DevKey(km *apikey.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, "API key window saat ini", map[string]any{
			"x_api_key":  km.Current(),
			"expires_at": km.ExpiresAt().Format(time.RFC3339),
		})
	}
}
