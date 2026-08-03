package handlers

import (
	tasklogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/public_leads"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/dto"
	"github.com/cryptogate/realestate/services/lead-service/internal/api/shared"
)

type Handler struct{ leads *tasklogic.PublicLeadsLogic }

func New(leads *tasklogic.PublicLeadsLogic) *Handler { return &Handler{leads: leads} }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	lead, err := h.leads.CreateAnonymousLead(r.Context(), request.Input(r.PathValue("id")))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, lead)
}
