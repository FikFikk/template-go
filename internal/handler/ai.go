package handler

import (
	"encoding/json"
	"net/http"

	"template-go/internal/response"
	"template-go/internal/service"
)

// AIHandler menangani endpoint terkait AI. Bergantung pada AIService
// (bukan langsung ke provider) agar mudah ditest & ditukar.
type AIHandler struct {
	svc *service.AIService
}

// NewAIHandler membuat handler dengan dependency service yang disuntikkan.
func NewAIHandler(svc *service.AIService) *AIHandler {
	return &AIHandler{svc: svc}
}

// askRequest adalah bentuk body untuk endpoint /ask.
type askRequest struct {
	Question string `json:"question"`
}

// Ask menerima pertanyaan dan meneruskannya ke model AI.
func (h *AIHandler) Ask(w http.ResponseWriter, r *http.Request) {
	var req askRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}
	if req.Question == "" {
		response.Error(w, http.StatusBadRequest, "field question wajib diisi")
		return
	}

	// Teruskan ke service; context request dibawa untuk cancellation/timeout.
	answer, err := h.svc.Ask(r.Context(), req.Question)
	if err != nil {
		// Error dari provider eksternal dianggap bad gateway.
		response.Error(w, http.StatusBadGateway, "gagal memproses ke AI: "+err.Error())
		return
	}

	response.Success(w, "jawaban AI", map[string]any{
		"question": req.Question,
		"answer":   answer,
	})
}
