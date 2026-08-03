package routes

import (
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/admin_analytics_overview/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/admin/analytics/overview", handler.Overview)
}
