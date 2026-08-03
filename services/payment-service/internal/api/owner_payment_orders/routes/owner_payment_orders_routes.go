package routes

import (
	"github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	for _, base := range []string{"/v1/payments/orders", "/v1/owner/payments/orders"} {
		m.HandleFunc("POST "+base, h.Create)
		m.HandleFunc("GET "+base+"/{id}", h.Detail)
		m.HandleFunc("POST "+base+"/{id}/checkout", h.Checkout)
		m.HandleFunc("GET "+base+"/{id}/status", h.Status)
	}
}
