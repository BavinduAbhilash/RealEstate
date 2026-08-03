package payment_webhooks

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// PaymentWebhooksLogic is the independently composable logic layer for the payment_webhooks API.
type PaymentWebhooksLogic struct {
	*gateway.GatewayRuntime
}

func NewPaymentWebhooksLogic(runtime *gateway.GatewayRuntime) *PaymentWebhooksLogic {
	return &PaymentWebhooksLogic{GatewayRuntime: runtime}
}
