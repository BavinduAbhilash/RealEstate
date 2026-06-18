package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleMe(w http.ResponseWriter, r *http.Request) {
	identity := identityFromHeaders(r)
	if identity.ProviderUID != "" {
		user, err := api.repo.UpsertUser(r.Context(), identity)
		if err != nil {
			writeRepositoryError(w, r, err, "user upsert failed")
			return
		}
		response.Write(w, r, http.StatusOK, user)
		return
	}
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	user, err := api.repo.GetUser(r.Context(), userID)
	if err != nil {
		writeRepositoryError(w, r, err, "user lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}

func (api *API) handleUpsertUser(w http.ResponseWriter, r *http.Request) {
	identity := identityFromHeaders(r)
	if identity.ProviderUID == "" {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "X-Provider-UID header required", nil)
		return
	}
	user, err := api.repo.UpsertUser(r.Context(), identity)
	if err != nil {
		writeRepositoryError(w, r, err, "user upsert failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}
