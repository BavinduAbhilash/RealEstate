package routes

import (
	"github.com/cryptogate/realestate/services/tour-service/internal/api/public_tours/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/public/tours/{slug}", h.Detail)
	m.HandleFunc("GET /v1/public/tours/{slug}/manifest", h.Manifest)
}
