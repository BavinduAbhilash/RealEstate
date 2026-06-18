package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/user-service/internal/repository"
)

func (api *API) handleUpsertOwnerProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var request ownerProfileRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	profile, err := api.repo.UpsertOwnerProfile(r.Context(), repository.OwnerProfileInput{
		UserID:            userID,
		FullName:          request.FullName,
		PreferredLanguage: request.PreferredLanguage,
	})
	if err != nil {
		writeRepositoryError(w, r, err, "owner profile upsert failed")
		return
	}
	response.Write(w, r, http.StatusOK, profile)
}

func (api *API) handleGetOwnerProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	profile, err := api.repo.GetOwnerProfile(r.Context(), userID)
	if err != nil {
		writeRepositoryError(w, r, err, "owner profile lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, profile)
}

func (api *API) handleUpsertBuyerProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var request buyerProfileRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	profile, err := api.repo.UpsertBuyerProfile(r.Context(), repository.BuyerProfileInput{
		UserID:             userID,
		PreferredLocations: request.PreferredLocations,
		BudgetMinLKR:       request.BudgetMinLKR,
		BudgetMaxLKR:       request.BudgetMaxLKR,
	})
	if err != nil {
		writeRepositoryError(w, r, err, "buyer profile upsert failed")
		return
	}
	response.Write(w, r, http.StatusOK, profile)
}

func (api *API) handleGetBuyerProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	profile, err := api.repo.GetBuyerProfile(r.Context(), userID)
	if err != nil {
		writeRepositoryError(w, r, err, "buyer profile lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, profile)
}
