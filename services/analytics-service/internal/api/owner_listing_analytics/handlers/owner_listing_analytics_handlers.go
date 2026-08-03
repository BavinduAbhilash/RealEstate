package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
	tasklogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/owner_listing_analytics"
	"net/http"
)

type Handler struct {
	analytics *tasklogic.OwnerListingAnalyticsLogic
}

func New(service *tasklogic.OwnerListingAnalyticsLogic) *Handler { return &Handler{analytics: service} }
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	ownerID := shared.UserID(r)
	if ownerID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	item, err := h.analytics.OwnerListingAnalytics(r.Context(), ownerID, r.PathValue("id"))
	if logic.IsNotFound(err) {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing analytics not found")
		return
	}
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not load listing analytics")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
