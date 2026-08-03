package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/admin_analytics_overview"
	"net/http"
)

type Handler struct {
	analytics *tasklogic.AdminAnalyticsOverviewLogic
}

func New(service *tasklogic.AdminAnalyticsOverviewLogic) *Handler {
	return &Handler{analytics: service}
}
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	if !shared.IsAdmin(r) {
		shared.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
		return
	}
	item, err := h.analytics.AdminAnalyticsOverview(r.Context())
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not load analytics overview")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
