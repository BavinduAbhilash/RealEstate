package httpapi

import (
	"database/sql"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleOwnerListingAnalytics(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	analytics, err := api.repo.OwnerListingAnalytics(r.Context(), ownerUserID, r.PathValue("id"))
	if err != nil {
		if err == sql.ErrNoRows {
			writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "listing analytics not found")
			return
		}
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not load listing analytics")
		return
	}
	response.Write(w, r, http.StatusOK, analytics)
}
