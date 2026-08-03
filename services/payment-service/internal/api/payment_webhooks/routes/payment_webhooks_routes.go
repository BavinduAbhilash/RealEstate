package routes

import (
	"github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("POST /v1/webhooks/mock-payment", h.Mock)
}
