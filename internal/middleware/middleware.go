package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"

	"template-go/internal/response"
)

// ctxKey adalah tipe privat untuk key context agar tidak bentrok antar-package.
type ctxKey string

// requestIDKey adalah key penyimpanan request ID di context.
const requestIDKey ctxKey = "request_id"

// HeaderRequestID adalah nama header request ID yang dikirim/diterima.
const HeaderRequestID = "X-Request-Id"

// statusRecorder membungkus ResponseWriter untuk menangkap status code.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// RequestID memastikan setiap request punya ID unik untuk korelasi log.
// Memakai ID dari header bila ada, atau generate UUID baru bila tidak.
func RequestID() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(HeaderRequestID)
			if id == "" {
				id = uuid.NewString()
			}
			// Simpan di context & kembalikan via header response.
			ctx := context.WithValue(r.Context(), requestIDKey, id)
			w.Header().Set(HeaderRequestID, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetRequestID mengambil request ID dari context (kosong bila tidak ada).
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// CORSConfig mengatur perilaku middleware CORS.
type CORSConfig struct {
	// AllowedOrigins daftar origin yang diizinkan. "*" berarti semua origin.
	AllowedOrigins []string
}

// CORS menambahkan header CORS. Bila origin request cocok dengan daftar
// (atau daftar mengandung "*"), origin tersebut diizinkan. Preflight
// OPTIONS langsung dibalas 204.
func CORS(cfg CORSConfig) func(http.Handler) http.Handler {
	// Bangun set untuk lookup cepat & deteksi wildcard.
	allowAll := false
	allowed := make(map[string]struct{}, len(cfg.AllowedOrigins))
	for _, o := range cfg.AllowedOrigins {
		o = strings.TrimSpace(o)
		if o == "*" {
			allowAll = true
		}
		if o != "" {
			allowed[o] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				_, ok := allowed[origin]
				if allowAll {
					// Saat wildcard, pantulkan origin agar kompatibel dengan kredensial.
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Add("Vary", "Origin")
				} else if ok {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Add("Vary", "Origin")
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Api-Key, X-Api-Dev, X-Request-Id")
			}

			// Preflight tidak perlu diteruskan ke handler.
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Logger mencatat setiap request HTTP beserta status dan durasinya.
func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			logger.Info("request",
				"request_id", GetRequestID(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration", time.Since(start).String(),
				"remote", r.RemoteAddr,
			)
		})
	}
}

// Recover menangkap panic agar server tidak crash dan tetap membalas 500.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic ter-recover",
						"error", err,
						"stack", string(debug.Stack()),
					)
					response.Error(w, http.StatusInternalServerError, "terjadi kesalahan internal")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Chain menerapkan beberapa middleware secara berurutan ke satu handler.
func Chain(h http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	// Terapkan dari belakang ke depan agar urutan eksekusi sesuai deklarasi.
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
