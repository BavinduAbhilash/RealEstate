package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_listings/dto"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	tasklogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_listings"
	"net/http"
)

type Handler struct{ admin *tasklogic.AdminListingsLogic }

func New(s *tasklogic.AdminListingsLogic) *Handler { return &Handler{admin: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	items, err := h.admin.ListListings(r.Context())
	if err != nil {
		shared.WriteStoreError(w, r, err, "listing list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	item, err := h.admin.GetListing(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteStoreError(w, r, err, "listing lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	item, err := h.admin.ReviewListing(r.Context(), logic.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: true})
	if err != nil {
		shared.WriteStoreError(w, r, err, "listing approval failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	var req dto.RejectRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	item, err := h.admin.ReviewListing(r.Context(), logic.ReviewInput{Actor: actor, EntityID: r.PathValue("id"), Approved: false, Reason: req.Reason})
	if err != nil {
		shared.WriteStoreError(w, r, err, "listing rejection failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
