package payment_webhooks

import domain "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"

// PaymentWebhooksLogic is the independently composable logic layer for the payment_webhooks API.
type PaymentWebhooksLogic struct {
	*domain.PaymentUseCases
}

func NewPaymentWebhooksLogic(store domain.Store) *PaymentWebhooksLogic {
	return &PaymentWebhooksLogic{PaymentUseCases: domain.NewPaymentUseCases(store)}
}
