package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/dto"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/owner_verification"
	"net/http"
)

type Handler struct {
	verification *tasklogic.OwnerVerificationLogic
}

func New(s *tasklogic.OwnerVerificationLogic) *Handler { return &Handler{verification: s} }
func (h *Handler) SubmitIdentity(w http.ResponseWriter, r *http.Request) {
	id, ok := requireUser(w, r)
	if !ok {
		return
	}
	var req dto.IdentityRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := h.verification.SubmitIdentity(r.Context(), req.Input(id))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	id, ok := requireUser(w, r)
	if !ok {
		return
	}
	items, err := h.verification.OwnerStatus(r.Context(), id)
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "verification status failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func (h *Handler) SubmitDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := requireUser(w, r)
	if !ok {
		return
	}
	var req dto.PropertyDocumentRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := h.verification.SubmitPropertyDocument(r.Context(), req.Input(id, r.PathValue("id")))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}
func (h *Handler) Documents(w http.ResponseWriter, r *http.Request) {
	id, ok := requireUser(w, r)
	if !ok {
		return
	}
	items, err := h.verification.OwnerPropertyDocuments(r.Context(), id, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "document list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := shared.UserID(r)
	if id == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return "", false
	}
	return id, true
}
