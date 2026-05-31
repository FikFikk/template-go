package response

import (
	"encoding/json"
	"net/http"
)

// Envelope adalah format standar response JSON aplikasi.
type Envelope struct {
	Success bool   `json:"success"`           // Status keberhasilan request
	Message string `json:"message,omitempty"` // Pesan ringkas untuk klien
	Data    any    `json:"data,omitempty"`    // Payload data (opsional)
	Error   string `json:"error,omitempty"`   // Detail error (opsional)
}

// JSON menulis response JSON dengan status code tertentu.
func JSON(w http.ResponseWriter, status int, payload Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// Error encoding diabaikan karena response sudah ter-commit ke client.
	_ = json.NewEncoder(w).Encode(payload)
}

// Success menulis response sukses (HTTP 200) dengan data.
func Success(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error menulis response gagal dengan status dan pesan error.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Envelope{
		Success: false,
		Error:   message,
	})
}
