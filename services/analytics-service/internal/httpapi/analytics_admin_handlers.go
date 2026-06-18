package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleAdminAnalyticsOverview(w http.ResponseWriter, r *http.Request) {
	if !isAdminRequest(r) {
		writeServiceError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
		return
	}
	overview, err := api.repo.AdminAnalyticsOverview(r.Context())
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not load analytics overview")
		return
	}
	response.Write(w, r, http.StatusOK, overview)
}
