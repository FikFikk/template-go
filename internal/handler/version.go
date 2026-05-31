package handler

import (
	"net/http"

	"template-go/internal/response"
	"template-go/internal/version"
)

// Version mengembalikan informasi versi build aplikasi. Endpoint publik.
func Version(w http.ResponseWriter, r *http.Request) {
	response.Success(w, "informasi versi", version.Get())
}
