package dto

type MockRequest struct {
	ProviderEventID   string         `json:"provider_event_id"`
	ProviderPaymentID string         `json:"provider_payment_id"`
	OrderID           string         `json:"order_id"`
	Status            string         `json:"status"`
	FailureReason     string         `json:"failure_reason"`
	RawPayload        map[string]any `json:"raw_payload"`
}
