package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/handlers"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /v1/public/listings/{id}/leads", handler.Create)
}
