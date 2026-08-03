package api

import (
	invoiceh "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_invoices/handlers"
	invoicer "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_invoices/routes"
	orderh "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/handlers"
	orderr "github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/routes"
	webhookh "github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/handlers"
	webhookr "github.com/cryptogate/realestate/services/payment-service/internal/api/payment_webhooks/routes"
	invoicelogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/owner_invoices"
	orderlogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/owner_payment_orders"
	webhooklogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payment_webhooks"
	domain "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"net/http"
)

type API struct {
	invoices *invoiceh.Handler
	orders   *orderh.Handler
	webhooks *webhookh.Handler
}

func New(invoices *invoicelogic.OwnerInvoicesLogic, orders *orderlogic.OwnerPaymentOrdersLogic, webhooks *webhooklogic.PaymentWebhooksLogic) *API {
	return &API{invoices: invoiceh.New(invoices), orders: orderh.New(orders), webhooks: webhookh.New(webhooks)}
}
func ComposePaymentAPISlicesFromStore(store domain.Store) *API {
	return New(invoicelogic.NewOwnerInvoicesLogic(store), orderlogic.NewOwnerPaymentOrdersLogic(store), webhooklogic.NewPaymentWebhooksLogic(store))
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	orderr.Register(m, a.orders)
	invoicer.Register(m, a.invoices)
	webhookr.Register(m, a.webhooks)
}
