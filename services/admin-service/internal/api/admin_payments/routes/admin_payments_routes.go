package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_payments/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/payments", h.List)
	m.HandleFunc("POST /v1/admin/payments/{id}/refund", h.Refund)
	m.HandleFunc("POST /v1/admin/payments/{id}/credit-owner", h.Credit)
}
