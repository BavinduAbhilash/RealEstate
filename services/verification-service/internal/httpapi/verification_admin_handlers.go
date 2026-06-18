package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

type rejectRequest struct {
	Reason string `json:"reason"`
}

func (api *API) handleAdminReviewQueue(w http.ResponseWriter, r *http.Request) {
	if !isAdminRequest(r) {
		writeServiceError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
		return
	}
	queue, err := api.repo.ReviewQueue(r.Context())
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "review queue failed")
		return
	}
	response.Write(w, r, http.StatusOK, queue)
}

func (api *API) handleAdminApprove(w http.ResponseWriter, r *http.Request) {
	if !isAdminRequest(r) {
		writeServiceError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
		return
	}
	if err := api.repo.AdminReview(r.Context(), userIDFromHeader(r), r.PathValue("id"), true, ""); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "verification item not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "approved"})
}

func (api *API) handleAdminReject(w http.ResponseWriter, r *http.Request) {
	if !isAdminRequest(r) {
		writeServiceError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
		return
	}
	var request rejectRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	if err := api.repo.AdminReview(r.Context(), userIDFromHeader(r), r.PathValue("id"), false, request.Reason); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "verification item not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "rejected"})
}
