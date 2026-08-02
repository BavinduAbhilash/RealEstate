package api

import (
	invoiceh "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_invoices/handlers"
	invoicer "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_invoices/routes"
	orderh "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/handlers"
	orderr "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/routes"
	webhookh "github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/handlers"
	webhookr "github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/routes"
	logic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"net/http"
)

type API struct {
	invoices *invoiceh.Handler
	orders   *orderh.Handler
	webhooks *webhookh.Handler
}

func New(store logic.Store) *API {
	service := logic.NewService(store)
	return &API{invoices: invoiceh.New(service), orders: orderh.New(service), webhooks: webhookh.New(service)}
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	orderr.Register(m, a.orders)
	invoicer.Register(m, a.invoices)
	webhookr.Register(m, a.webhooks)
}
