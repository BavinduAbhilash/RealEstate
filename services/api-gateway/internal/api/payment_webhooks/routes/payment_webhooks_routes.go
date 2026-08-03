package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/handlers"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.PaymentWebhooksHandlers) []routepolicy.Route {
	r := routepolicy.New("webhooks.mock-payment", http.MethodPost, "/v1/webhooks/mock-payment", "payment-service", routepolicy.AuthPublic, routepolicy.TrafficWebhook, h.Mock)
	r.IdempotencyRequired = true
	return []routepolicy.Route{r}
}
