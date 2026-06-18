package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

func (api *API) handleListListings(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	items, err := api.repo.ListListings(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "listing list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleGetListing(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	item, err := api.repo.GetListing(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepositoryError(w, r, err, "listing lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleApproveListing(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := api.repo.ReviewListing(r.Context(), repository.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: true})
	if err != nil {
		writeRepositoryError(w, r, err, "listing approval failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleRejectListing(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var request rejectRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	item, err := api.repo.ReviewListing(r.Context(), repository.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: false, Reason: request.Reason})
	if err != nil {
		writeRepositoryError(w, r, err, "listing rejection failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
