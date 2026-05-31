package handler

import (
	"net/http"

	"template-go/internal/response"
)

// Ping adalah contoh endpoint terproteksi yang membutuhkan API key valid.
func Ping(w http.ResponseWriter, r *http.Request) {
	response.Success(w, "pong", map[string]any{
		"message": "request terautentikasi dengan benar",
	})
}
