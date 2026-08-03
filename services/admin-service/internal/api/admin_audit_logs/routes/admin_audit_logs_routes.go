package routes

import (
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_audit_logs/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("GET /v1/admin/audit-logs", h.List)
}
