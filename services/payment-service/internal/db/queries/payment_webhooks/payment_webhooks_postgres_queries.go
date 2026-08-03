package payment_webhooks

import storage "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payments"

// PaymentWebhooksQueries is the database layer owned by the payment_webhooks API slice.
type PaymentWebhooksQueries struct {
	*storage.PostgresPaymentRepository
}

func NewPaymentWebhooksQueries(repository *storage.PostgresPaymentRepository) *PaymentWebhooksQueries {
	return &PaymentWebhooksQueries{PostgresPaymentRepository: repository}
}
