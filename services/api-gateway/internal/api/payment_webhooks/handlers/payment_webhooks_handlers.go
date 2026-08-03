package handlers

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	webhookdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	webhooklogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/payment_webhooks"
)

type PaymentWebhooksHandlers struct {
	logic *webhooklogic.PaymentWebhooksLogic
}

func NewPaymentWebhooksHandlers(logic *webhooklogic.PaymentWebhooksLogic) *PaymentWebhooksHandlers {
	return &PaymentWebhooksHandlers{logic: logic}
}

func (handler *PaymentWebhooksHandlers) Mock(w http.ResponseWriter, r *http.Request) {
	var input webhookdto.MockRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	order, duplicate, err := handler.logic.CompleteMockPayment(input.OrderID, input.ProviderEventID, input.ProviderPaymentID, input.Status, input.RawPayload)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"order": order, "duplicate": duplicate})
}
