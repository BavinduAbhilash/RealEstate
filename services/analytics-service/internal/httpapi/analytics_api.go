package httpapi

import "net/http"

type API struct {
	repo AnalyticsRepository
}

func New(repo AnalyticsRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/public/analytics/events", api.handleRecordPublicEvent)
	mux.HandleFunc("GET /v1/owner/listings/{id}/analytics", api.handleOwnerListingAnalytics)
	mux.HandleFunc("GET /v1/admin/analytics/overview", api.handleAdminAnalyticsOverview)
}
