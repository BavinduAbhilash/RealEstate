package routes

import (
	"github.com/cryptogate/realestate/services/user-service/internal/api/auth_users/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/me", handler.Me)
	mux.HandleFunc("POST /v1/auth/users", handler.Upsert)
}
