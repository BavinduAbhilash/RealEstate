package routes

import (
	"github.com/cryptogate/realestate/services/user-service/internal/api/admin_users/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("POST /v1/admin/users/{id}/roles", h.AssignRole)
	mux.HandleFunc("POST /v1/admin/users/{id}/suspend", h.Suspend)
	mux.HandleFunc("POST /v1/admin/users/{id}/activate", h.Activate)
}
