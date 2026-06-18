package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handlePublicTrustScore(w http.ResponseWriter, r *http.Request) {
	score, err := api.repo.PublicTrustScore(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "trust score not found")
		return
	}
	response.Write(w, r, http.StatusOK, score)
}
