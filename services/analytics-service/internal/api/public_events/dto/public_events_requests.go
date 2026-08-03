package dto

import (
	"encoding/json"

	logic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
)

type RecordRequest struct {
	PropertyID   string         `json:"property_id"`
	TourID       string         `json:"tour_id"`
	AnonymousID  string         `json:"anonymous_id"`
	EventType    string         `json:"event_type"`
	EventPayload map[string]any `json:"event_payload"`
}

func (r RecordRequest) Input(userAgent string) (logic.EventInput, error) {
	payload, err := json.Marshal(r.EventPayload)
	return logic.EventInput{PropertyID: r.PropertyID, TourID: r.TourID, AnonymousID: r.AnonymousID, EventType: r.EventType, EventPayload: payload, UserAgent: userAgent}, err
}
