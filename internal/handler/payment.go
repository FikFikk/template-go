package handler

import (
	"encoding/json"
	"net/http"

	"template-go/internal/integration/payment"
	"template-go/internal/response"
)

// PaymentHandler menangani endpoint terkait pembayaran.
type PaymentHandler struct {
	client *payment.Client
}

// NewPaymentHandler membuat handler dengan dependency client payment.
func NewPaymentHandler(client *payment.Client) *PaymentHandler {
	return &PaymentHandler{client: client}
}

// chargeRequest adalah bentuk body untuk endpoint /charge.
type chargeRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

// Charge membuat transaksi pembayaran baru lewat gateway.
func (h *PaymentHandler) Charge(w http.ResponseWriter, r *http.Request) {
	var req chargeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	// Teruskan ke gateway; context request dibawa untuk cancellation/timeout.
	res, err := h.client.CreateCharge(r.Context(), payment.ChargeRequest{
		OrderID: req.OrderID,
		Amount:  req.Amount,
	})
	if err != nil {
		// Error dari gateway eksternal dianggap bad gateway.
		response.Error(w, http.StatusBadGateway, "gagal memproses pembayaran: "+err.Error())
		return
	}

	response.Success(w, "transaksi dibuat", res)
}
