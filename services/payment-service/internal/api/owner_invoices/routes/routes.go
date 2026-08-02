package routes

import (
	"github.com/cryptogate/realestate/services/payment-service/internal/api/owner_invoices/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/invoices", h.List)
	m.HandleFunc("GET /v1/owner/invoices", h.List)
}
