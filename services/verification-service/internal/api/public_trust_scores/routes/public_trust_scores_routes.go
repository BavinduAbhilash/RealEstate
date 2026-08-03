package routes

import (
	"github.com/cryptogate/realestate/services/verification-service/internal/api/public_trust_scores/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/public/listings/{id}/trust-score", h.Detail)
}
