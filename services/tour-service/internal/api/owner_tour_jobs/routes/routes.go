package routes

import (
	"github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("POST /v1/listings/{id}/tour-jobs", h.Create)
	m.HandleFunc("POST /v1/owner/listings/{id}/tour-jobs", h.Create)
	m.HandleFunc("GET /v1/owner/tour-jobs/{id}", h.Detail)
	m.HandleFunc("POST /v1/owner/tour-jobs/{id}/cancel", h.Cancel)
}
