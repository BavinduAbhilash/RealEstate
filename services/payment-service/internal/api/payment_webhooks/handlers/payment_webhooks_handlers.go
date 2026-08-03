package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/dto"
	"github.com/cryptogate/realestate/services/payment-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payment_webhooks"
	logic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"net/http"
)

type Handler struct {
	payments *tasklogic.PaymentWebhooksLogic
}

func New(s *tasklogic.PaymentWebhooksLogic) *Handler { return &Handler{payments: s} }
func (h *Handler) Mock(w http.ResponseWriter, r *http.Request) {
	var req dto.MockRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	signature := r.Header.Get("X-Mock-Signature")
	var result *logic.WebhookResult
	var err error
	switch req.Status {
	case "", "success", "payment_success":
		result, err = h.payments.RecordWebhookSuccess(r.Context(), logic.WebhookSuccessInput{Provider: "mock", ProviderEventID: req.ProviderEventID, ProviderPaymentID: req.ProviderPaymentID, OrderID: req.OrderID, RawPayload: req.RawPayload, Signature: signature})
	case "failed", "failure", "payment_failed":
		result, err = h.payments.RecordWebhookFailure(r.Context(), logic.WebhookFailureInput{Provider: "mock", ProviderEventID: req.ProviderEventID, ProviderPaymentID: req.ProviderPaymentID, OrderID: req.OrderID, FailureReason: req.FailureReason, RawPayload: req.RawPayload, Signature: signature})
	default:
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "unsupported mock webhook status")
		return
	}
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusOK, result)
}
