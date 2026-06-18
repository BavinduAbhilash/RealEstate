package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

func (api *API) handleListVerification(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	queue, err := api.repo.ListVerification(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "verification queue failed")
		return
	}
	response.Write(w, r, http.StatusOK, queue)
}

func (api *API) handleApproveVerification(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	result, err := api.repo.ReviewVerification(r.Context(), repository.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: true})
	if err != nil {
		writeRepositoryError(w, r, err, "verification approval failed")
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (api *API) handleRejectVerification(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var request rejectRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	result, err := api.repo.ReviewVerification(r.Context(), repository.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: false, Reason: request.Reason})
	if err != nil {
		writeRepositoryError(w, r, err, "verification rejection failed")
		return
	}
	response.Write(w, r, http.StatusOK, result)
}
