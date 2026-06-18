package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/payment-service/internal/repository"
)

type mockWebhookRequest struct {
	ProviderEventID   string         `json:"provider_event_id"`
	ProviderPaymentID string         `json:"provider_payment_id"`
	OrderID           string         `json:"order_id"`
	Status            string         `json:"status"`
	FailureReason     string         `json:"failure_reason"`
	RawPayload        map[string]any `json:"raw_payload"`
}

func (api *API) handleMockPaymentWebhook(w http.ResponseWriter, r *http.Request) {
	var request mockWebhookRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	var result *repository.WebhookResult
	var err error
	switch request.Status {
	case "", "success", "payment_success":
		result, err = api.repo.RecordWebhookSuccess(r.Context(), repository.WebhookSuccessInput{
			Provider:          "mock",
			ProviderEventID:   request.ProviderEventID,
			ProviderPaymentID: request.ProviderPaymentID,
			OrderID:           request.OrderID,
			RawPayload:        request.RawPayload,
			Signature:         r.Header.Get("X-Mock-Signature"),
		})
	case "failed", "failure", "payment_failed":
		result, err = api.repo.RecordWebhookFailure(r.Context(), repository.WebhookFailureInput{
			Provider:          "mock",
			ProviderEventID:   request.ProviderEventID,
			ProviderPaymentID: request.ProviderPaymentID,
			OrderID:           request.OrderID,
			FailureReason:     request.FailureReason,
			RawPayload:        request.RawPayload,
			Signature:         r.Header.Get("X-Mock-Signature"),
		})
	default:
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "unsupported mock webhook status")
		return
	}
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusOK, result)
}
