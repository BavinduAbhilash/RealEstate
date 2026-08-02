package handlers

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/dto"
	"github.com/cryptogate/realestate/services/analytics-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
)

type Handler struct{ analytics *logic.Service }

func New(service *logic.Service) *Handler { return &Handler{analytics: service} }

func (h *Handler) Record(w http.ResponseWriter, r *http.Request) {
	var request dto.RecordRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	input, err := request.Input(r.UserAgent())
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid event payload")
		return
	}
	event, err := h.analytics.RecordEvent(r.Context(), input)
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, event)
}
