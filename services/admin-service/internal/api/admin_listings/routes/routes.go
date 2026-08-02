package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_listings/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/listings", h.List)
	m.HandleFunc("GET /v1/admin/listings/{id}", h.Detail)
	m.HandleFunc("POST /v1/admin/listings/{id}/approve", h.Approve)
	m.HandleFunc("POST /v1/admin/listings/{id}/reject", h.Reject)
}
