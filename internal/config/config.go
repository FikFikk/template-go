package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config menampung seluruh konfigurasi aplikasi yang dibaca dari environment.
type Config struct {
	AppName        string        // Nama aplikasi
	AppEnv         string        // Lingkungan: development | staging | production
	Port           string        // Port HTTP server
	APIKeySecret   string        // Secret untuk men-generate API key berbasis waktu
	APIKeyRotation time.Duration // Interval rotasi API key (default 30 menit)
	APIDevKey      string        // API key statis khusus development

	// CORSAllowedOrigins daftar origin yang diizinkan (dipisah koma).
	// Kosong = CORS nonaktif. "*" = izinkan semua origin.
	CORSAllowedOrigins []string

	// --- Integrasi eksternal: AI provider ---
	AIProvider string // Pilihan provider: "openai" | "anthropic" (default openai)
	AIAPIKey   string // API key dari penyedia AI (mis. OpenAI)
	AIBaseURL  string // Base URL API AI (opsional, ada default)
	AIModel    string // Model default (opsional, ada default)

	// --- Database ---
	DBDriver string // "mysql" | "postgres" (kosong = database nonaktif)
	DBDSN    string // Data Source Name / string koneksi

	// --- MongoDB (terpisah dari SQL karena driver & API berbeda) ---
	MongoURI      string // Connection string (kosong = MongoDB nonaktif)
	MongoDatabase string // Nama database default

	// --- Integrasi payment gateway ---
	PaymentAPIKey  string // Server/secret key gateway
	PaymentBaseURL string // Base URL API gateway

	// --- Integrasi API project lain (service-to-service) ---
	PartnerAPIKey  string // API key untuk service partner
	PartnerBaseURL string // Base URL service partner
}

// Load membaca file .env (jika ada) lalu memetakan environment ke struct Config.
func Load() (*Config, error) {
	// File .env bersifat opsional; di production biasanya pakai env asli.
	_ = godotenv.Load()

	cfg := &Config{
		AppName:        getEnv("APP_NAME", "template-go"),
		AppEnv:         getEnv("APP_ENV", "development"),
		Port:           getEnv("PORT", "8080"),
		APIKeySecret:   getEnv("API_KEY_SECRET", ""),
		APIKeyRotation: getEnvDuration("API_KEY_ROTATION", 30*time.Minute),
		APIDevKey:      getEnv("API_DEV_KEY", "ashari0716"),

		CORSAllowedOrigins: getEnvSlice("CORS_ALLOWED_ORIGINS"),

		AIProvider: getEnv("AI_PROVIDER", "openai"),
		AIAPIKey:   getEnv("AI_API_KEY", ""),
		AIBaseURL:  getEnv("AI_BASE_URL", ""),
		AIModel:    getEnv("AI_MODEL", ""),

		DBDriver: getEnv("DB_DRIVER", ""),
		DBDSN:    getEnv("DB_DSN", ""),

		MongoURI:      getEnv("MONGO_URI", ""),
		MongoDatabase: getEnv("MONGO_DATABASE", ""),

		PaymentAPIKey:  getEnv("PAYMENT_API_KEY", ""),
		PaymentBaseURL: getEnv("PAYMENT_BASE_URL", ""),

		PartnerAPIKey:  getEnv("PARTNER_API_KEY", ""),
		PartnerBaseURL: getEnv("PARTNER_BASE_URL", ""),
	}
	if cfg.APIKeySecret == "" {
		return nil, fmt.Errorf("API_KEY_SECRET wajib diisi pada environment")
	}

	return cfg, nil
}

// getEnv mengambil nilai env atau memakai default bila kosong.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvSlice mem-parse env berisi daftar dipisah koma menjadi slice.
// Nilai kosong menghasilkan slice nil. Spasi di tiap item dipangkas.
func getEnvSlice(key string) []string {
	v := os.Getenv(key)
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// getEnvDuration mem-parse env bertipe durasi (mis. "30m", "1h"), fallback bila gagal.
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	// Dukung format durasi Go ("30m") maupun angka menit polos ("30").
	if d, err := time.ParseDuration(v); err == nil {
		return d
	}
	if n, err := strconv.Atoi(v); err == nil {
		return time.Duration(n) * time.Minute
	}
	return fallback
}
