package handler

import (
	"context"
	"net/http"
	"runtime"
	"time"

	"template-go/internal/response"
)

// startedAt menandai waktu boot untuk menghitung uptime.
var startedAt = time.Now()

// DBHealthChecker adalah kontrak minimal untuk cek kesehatan sebuah datastore.
// Memakai interface agar handler tidak terikat ke implementasi konkret
// (berlaku untuk SQL, MongoDB, atau datastore lain).
type DBHealthChecker interface {
	Health(ctx context.Context) error
}

// HealthHandler menampung dependency opsional untuk health check.
// checkers berisi datastore bernama (mis. "database", "mongodb") yang
// kesehatannya ikut diperiksa. Boleh kosong bila tak ada datastore aktif.
type HealthHandler struct {
	checkers map[string]DBHealthChecker
}

// NewHealthHandler membuat handler health. checkers boleh nil/kosong.
func NewHealthHandler(checkers map[string]DBHealthChecker) *HealthHandler {
	return &HealthHandler{checkers: checkers}
}

// Check menangani health check. Endpoint ini bersifat publik (tanpa API key).
// Setiap datastore yang dikonfigurasi ikut diperiksa kesehatannya.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"status":     "ok",
		"uptime":     time.Since(startedAt).String(),
		"go_version": runtime.Version(),
		"time":       time.Now().Format(time.RFC3339),
	}

	// Periksa setiap datastore yang aktif; degrade bila ada yang gagal.
	degraded := false
	for name, checker := range h.checkers {
		if err := checker.Health(r.Context()); err != nil {
			data[name] = "down"
			degraded = true
		} else {
			data[name] = "ok"
		}
	}

	if degraded {
		data["status"] = "degraded"
		response.JSON(w, http.StatusServiceUnavailable, response.Envelope{
			Success: false,
			Message: "service degraded",
			Data:    data,
			Error:   "ada datastore yang tidak sehat",
		})
		return
	}

	response.Success(w, "service sehat", data)
}
