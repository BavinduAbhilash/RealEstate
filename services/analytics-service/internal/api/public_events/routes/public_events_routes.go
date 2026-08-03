package routes

import (
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /v1/public/analytics/events", handler.Record)
}
