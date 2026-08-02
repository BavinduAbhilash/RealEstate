package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_verification/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/verification", h.List)
	m.HandleFunc("POST /v1/admin/verification/{id}/approve", h.Approve)
	m.HandleFunc("POST /v1/admin/verification/{id}/reject", h.Reject)
}
