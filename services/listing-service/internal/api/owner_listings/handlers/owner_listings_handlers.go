package handlers

import (
	"context"
	tasklogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/owner_listings"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/dto"
	"github.com/cryptogate/realestate/services/listing-service/internal/api/shared"
)

type Handler struct {
	listings *tasklogic.OwnerListingsLogic
}

func New(listings *tasklogic.OwnerListingsLogic) *Handler {
	return &Handler{listings: listings}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.CreateRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := h.listings.CreateProperty(r.Context(), request.Input(ownerID))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	items, err := h.listings.ListOwnerProperties(r.Context(), ownerID)
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "listing list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	item, err := h.listings.GetOwnerProperty(r.Context(), ownerID, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.UpdateRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := h.listings.UpdateOwnerProperty(r.Context(), ownerID, r.PathValue("id"), request.Input())
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "editable listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	if err := h.listings.DeleteDraftProperty(r.Context(), ownerID, r.PathValue("id")); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "draft listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "deleted"})
}

func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, "pending_review", h.listings.SubmitForReview)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, "published", h.listings.Publish)
}

func (h *Handler) Unpublish(w http.ResponseWriter, r *http.Request) {
	h.updateStatus(w, r, "unpublished", h.listings.Unpublish)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request, status string, useCase func(context.Context, string, string) error) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	if err := useCase(r.Context(), ownerID, r.PathValue("id")); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": status})
}

func requireOwner(w http.ResponseWriter, r *http.Request) (string, bool) {
	ownerID := shared.UserID(r)
	if ownerID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return "", false
	}
	return ownerID, true
}
