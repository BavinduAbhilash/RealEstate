package routes

import (
	"github.com/cryptogate/realestate/services/user-service/internal/api/owner_profiles/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("POST /v1/owner/profile", h.Upsert)
	mux.HandleFunc("PATCH /v1/owner/profile", h.Upsert)
	mux.HandleFunc("GET /v1/owner/profile", h.Get)
}
