package payment_webhooks

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// PaymentWebhooksQueries is the data layer owned by the payment_webhooks API slice.
type PaymentWebhooksQueries struct {
	*memory.Store
}

func NewPaymentWebhooksQueries(store *memory.Store) *PaymentWebhooksQueries {
	return &PaymentWebhooksQueries{Store: store}
}
