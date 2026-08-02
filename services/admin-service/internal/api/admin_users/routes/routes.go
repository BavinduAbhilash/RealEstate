package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_users/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/users", h.List)
	m.HandleFunc("POST /v1/admin/users/{id}/suspend", h.Suspend)
	m.HandleFunc("POST /v1/admin/users/{id}/activate", h.Activate)
}
