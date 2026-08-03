package routes

import (
	"github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tours/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("POST /v1/owner/tours/{id}/publish", h.Publish)
}
