package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_users/dto"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	tasklogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_users"
	"net/http"
)

type Handler struct{ admin *tasklogic.AdminUsersLogic }

func New(s *tasklogic.AdminUsersLogic) *Handler { return &Handler{admin: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	items, err := h.admin.ListUsers(r.Context())
	if err != nil {
		shared.WriteStoreError(w, r, err, "user list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func (h *Handler) Suspend(w http.ResponseWriter, r *http.Request) {
	h.status(w, r, string(dto.StatusSuspended), "user suspension failed")
}
func (h *Handler) Activate(w http.ResponseWriter, r *http.Request) {
	h.status(w, r, string(dto.StatusActive), "user activation failed")
}
func (h *Handler) status(w http.ResponseWriter, r *http.Request, status, fallback string) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	item, err := h.admin.UpdateUserStatus(r.Context(), logic.UserStatusInput{Actor: actor, UserID: r.PathValue("id"), Status: status})
	if err != nil {
		shared.WriteStoreError(w, r, err, fallback)
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
