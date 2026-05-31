package router

import (
	"log/slog"
	"net/http"

	"template-go/internal/apikey"
	"template-go/internal/config"
	"template-go/internal/handler"
	"template-go/internal/middleware"
)

// Deps menampung seluruh dependency yang dibutuhkan router.
// Field bertanda opsional boleh nil bila integrasi tidak dikonfigurasi.
type Deps struct {
	Config         *config.Config
	KeyManager     *apikey.Manager
	Logger         *slog.Logger
	HealthHandler  *handler.HealthHandler  // Wajib
	AIHandler      *handler.AIHandler      // Opsional
	PaymentHandler *handler.PaymentHandler // Opsional
}

// New merakit seluruh route dan middleware menjadi satu http.Handler.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	cfg := d.Config

	// Tentukan apakah dev key boleh dipakai (hanya di luar production).
	allowDev := cfg.AppEnv != "production"

	// Middleware autentikasi API key untuk route terproteksi.
	apiKeyMW := middleware.APIKey(middleware.APIKeyConfig{
		Manager:  d.KeyManager,
		DevKey:   cfg.APIDevKey,
		AllowDev: allowDev,
	})

	// --- Route publik (tanpa API key) ---
	mux.HandleFunc("GET /health", d.HealthHandler.Check)
	mux.HandleFunc("GET /version", handler.Version)

	// --- Route terproteksi (wajib API key) ---
	mux.Handle("GET /api/v1/ping", apiKeyMW(http.HandlerFunc(handler.Ping)))

	// Endpoint AI hanya didaftarkan bila integrasi dikonfigurasi.
	if d.AIHandler != nil {
		mux.Handle("POST /api/v1/ai/ask", apiKeyMW(http.HandlerFunc(d.AIHandler.Ask)))
	}

	// Endpoint payment hanya didaftarkan bila integrasi dikonfigurasi.
	if d.PaymentHandler != nil {
		mux.Handle("POST /api/v1/payment/charge", apiKeyMW(http.HandlerFunc(d.PaymentHandler.Charge)))
	}

	// --- Route khusus development: lihat API key aktif ---
	if allowDev {
		mux.Handle("GET /dev/api-key", apiKeyMW(handler.DevKey(d.KeyManager)))
	}

	// Middleware global (urutan eksekusi sesuai deklarasi):
	// RequestID terluar agar ID tersedia di seluruh chain, lalu Recover,
	// CORS, dan Logger. CORS hanya aktif bila ada origin yang dikonfigurasi.
	chain := []func(http.Handler) http.Handler{
		middleware.RequestID(),
		middleware.Recover(d.Logger),
	}
	if len(cfg.CORSAllowedOrigins) > 0 {
		chain = append(chain, middleware.CORS(middleware.CORSConfig{
			AllowedOrigins: cfg.CORSAllowedOrigins,
		}))
	}
	chain = append(chain, middleware.Logger(d.Logger))

	return middleware.Chain(mux, chain...)
}
