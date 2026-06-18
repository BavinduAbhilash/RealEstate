package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

type leadStatusRequest struct {
	Status string `json:"status"`
}

func (api *API) handleOwnerListLeads(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	leads, err := api.repo.ListOwnerLeads(r.Context(), ownerID)
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "list leads failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": leads, "total": len(leads)})
}

func (api *API) handleOwnerGetLead(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	lead, err := api.repo.GetOwnerLead(r.Context(), ownerID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, lead)
}

func (api *API) handleOwnerUpdateLeadStatus(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request leadStatusRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	if err := api.repo.UpdateOwnerLeadStatus(r.Context(), ownerID, r.PathValue("id"), request.Status); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": request.Status})
}
