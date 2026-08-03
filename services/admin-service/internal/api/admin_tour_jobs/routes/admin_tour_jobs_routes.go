package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_tour_jobs/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/tour-jobs", h.List)
	m.HandleFunc("GET /v1/admin/tour-jobs/{id}", h.Detail)
	m.HandleFunc("POST /v1/admin/tour-jobs/{id}/retry", h.Retry)
	m.HandleFunc("POST /v1/admin/tour-jobs/{id}/cancel", h.Cancel)
}
