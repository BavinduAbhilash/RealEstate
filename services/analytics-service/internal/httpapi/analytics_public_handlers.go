package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/analytics-service/internal/repository"
)

type analyticsEventRequest struct {
	PropertyID   string         `json:"property_id"`
	TourID       string         `json:"tour_id"`
	AnonymousID  string         `json:"anonymous_id"`
	EventType    string         `json:"event_type"`
	EventPayload map[string]any `json:"event_payload"`
}

func (api *API) handleRecordPublicEvent(w http.ResponseWriter, r *http.Request) {
	var request analyticsEventRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	payload, err := json.Marshal(request.EventPayload)
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid event payload")
		return
	}
	event, err := api.repo.RecordEvent(r.Context(), repository.EventInput{
		PropertyID:   request.PropertyID,
		TourID:       request.TourID,
		AnonymousID:  request.AnonymousID,
		EventType:    request.EventType,
		EventPayload: payload,
		UserAgent:    r.UserAgent(),
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, event)
}
