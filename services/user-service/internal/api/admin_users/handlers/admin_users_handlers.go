package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/user-service/internal/api/admin_users/dto"
	"github.com/cryptogate/realestate/services/user-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/user-service/internal/logic/admin_users"
	"net/http"
	"strings"
)

type Handler struct{ users *tasklogic.AdminUsersLogic }

func New(s *tasklogic.AdminUsersLogic) *Handler { return &Handler{users: s} }
func (h *Handler) AssignRole(w http.ResponseWriter, r *http.Request) {
	if !shared.RequireAdmin(w, r) {
		return
	}
	var request dto.AssignRoleRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	role := strings.TrimSpace(request.Role)
	if role == "" {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "role is required", nil)
		return
	}
	if err := h.users.AssignRole(r.Context(), r.PathValue("id"), role); err != nil {
		shared.WriteStoreError(w, r, err, "role assignment failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"user_id": r.PathValue("id"), "role": role})
}
func (h *Handler) Suspend(w http.ResponseWriter, r *http.Request) {
	if !shared.RequireAdmin(w, r) {
		return
	}
	user, err := h.users.Suspend(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteStoreError(w, r, err, "user suspension failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}
func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	if !shared.RequireAdmin(w, r) {
		return
	}
	user, err := h.users.Activate(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteStoreError(w, r, err, "user activation failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}
