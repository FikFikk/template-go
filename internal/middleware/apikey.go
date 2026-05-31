package middleware

import (
	"net/http"

	"template-go/internal/apikey"
	"template-go/internal/response"
)

// APIKeyConfig menampung dependensi untuk middleware autentikasi API key.
type APIKeyConfig struct {
	Manager   *apikey.Manager // Manager key berotasi
	DevKey    string          // Key statis untuk development
	AllowDev  bool            // Apakah dev key diizinkan (hanya non-production)
	HeaderKey string          // Nama header, default "X-Api-Key"
	DevHeader string          // Nama header dev, default "X-Api-Dev"
}

// APIKey membuat middleware yang mewajibkan header API key valid di setiap request.
//
// Aturan:
//   - Header "X-Api-Key" harus berisi key yang valid untuk window 30 menit, ATAU
//   - Header "X-Api-Dev" berisi dev key statis (hanya bila AllowDev true).
func APIKey(cfg APIKeyConfig) func(http.Handler) http.Handler {
	// Set default nama header bila tidak diisi.
	if cfg.HeaderKey == "" {
		cfg.HeaderKey = "X-Api-Key"
	}
	if cfg.DevHeader == "" {
		cfg.DevHeader = "X-Api-Dev"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Jalur development: terima dev key statis bila diizinkan.
			if cfg.AllowDev {
				if dev := r.Header.Get(cfg.DevHeader); dev != "" && dev == cfg.DevKey {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Jalur produksi: validasi API key berotasi.
			key := r.Header.Get(cfg.HeaderKey)
			if key == "" {
				response.Error(w, http.StatusUnauthorized, "header "+cfg.HeaderKey+" wajib diisi")
				return
			}
			if !cfg.Manager.Validate(key) {
				response.Error(w, http.StatusUnauthorized, "API key tidak valid atau sudah kedaluwarsa")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
