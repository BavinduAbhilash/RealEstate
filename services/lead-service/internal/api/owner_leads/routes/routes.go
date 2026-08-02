package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/handlers"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/owner/leads", handler.List)
	mux.HandleFunc("GET /v1/owner/leads/{id}", handler.Detail)
	mux.HandleFunc("PATCH /v1/owner/leads/{id}/status", handler.UpdateStatus)
}
