package routes

import (
	"github.com/cryptogate/realestate/services/user-service/internal/api/buyer_profiles/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("POST /v1/buyer/profile", h.Upsert)
	mux.HandleFunc("GET /v1/buyer/profile", h.Get)
}
