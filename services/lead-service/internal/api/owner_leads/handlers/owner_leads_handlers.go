package handlers

import (
	tasklogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/owner_leads"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/dto"
	"github.com/cryptogate/realestate/services/lead-service/internal/api/shared"
)

type Handler struct{ leads *tasklogic.OwnerLeadsLogic }

func New(leads *tasklogic.OwnerLeadsLogic) *Handler { return &Handler{leads: leads} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	leads, err := h.leads.ListOwnerLeads(r.Context(), ownerID)
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "list leads failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": leads, "total": len(leads)})
}

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	lead, err := h.leads.GetOwnerLead(r.Context(), ownerID, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, lead)
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.UpdateStatusRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	if err := h.leads.UpdateOwnerLeadStatus(r.Context(), ownerID, r.PathValue("id"), request.Status); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": request.Status})
}

func requireOwner(w http.ResponseWriter, r *http.Request) (string, bool) {
	ownerID := shared.UserID(r)
	if ownerID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return "", false
	}
	return ownerID, true
}
