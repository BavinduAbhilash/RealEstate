package httpapi

import (
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleAssignRole(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var request roleRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	role := strings.TrimSpace(request.Role)
	if role == "" {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "role is required", nil)
		return
	}
	if err := api.repo.AssignRole(r.Context(), r.PathValue("id"), role); err != nil {
		writeRepositoryError(w, r, err, "role assignment failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"user_id": r.PathValue("id"), "role": role})
}

func (api *API) handleSuspendUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	user, err := api.repo.UpdateUserStatus(r.Context(), r.PathValue("id"), "suspended")
	if err != nil {
		writeRepositoryError(w, r, err, "user suspension failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}

func (api *API) handleActivateUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	user, err := api.repo.UpdateUserStatus(r.Context(), r.PathValue("id"), "active")
	if err != nil {
		writeRepositoryError(w, r, err, "user activation failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}
