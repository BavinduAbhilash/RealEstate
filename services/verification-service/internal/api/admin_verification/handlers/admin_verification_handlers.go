package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/admin_verification/dto"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/admin_verification"
	"net/http"
)

type Handler struct {
	verification *tasklogic.AdminVerificationLogic
}

func New(s *tasklogic.AdminVerificationLogic) *Handler { return &Handler{verification: s} }
func (h *Handler) Queue(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	item, err := h.verification.ReviewQueue(r.Context())
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "review queue failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	if err := h.verification.Approve(r.Context(), shared.UserID(r), r.PathValue("id")); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "verification item not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "approved"})
}
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r) {
		return
	}
	var req dto.RejectRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	if err := h.verification.Reject(r.Context(), shared.UserID(r), r.PathValue("id"), req.Reason); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "verification item not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "rejected"})
}
func requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if shared.IsAdmin(r) {
		return true
	}
	shared.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required")
	return false
}
