package routes

import (
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/owner_listing_analytics/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/owner/listings/{id}/analytics", handler.Detail)
}
