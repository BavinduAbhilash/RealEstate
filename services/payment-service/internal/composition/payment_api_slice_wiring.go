package composition

import (
	api "github.com/cryptogate/realestate/services/payment-service/internal/api"
	ownerinvoicesdb "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/owner_invoices"
	ownerpaymentordersdb "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/owner_payment_orders"
	paymentwebhooksdb "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payment_webhooks"
	storage "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payments"
	ownerinvoiceslogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/owner_invoices"
	ownerpaymentorderslogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/owner_payment_orders"
	paymentwebhookslogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payment_webhooks"
)

// ComposePaymentAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposePaymentAPISlices(repository *storage.PostgresPaymentRepository) *api.API {
	ownerInvoicesQueries := ownerinvoicesdb.NewOwnerInvoicesQueries(repository)
	ownerInvoicesLogic := ownerinvoiceslogic.NewOwnerInvoicesLogic(ownerInvoicesQueries)
	ownerPaymentOrdersQueries := ownerpaymentordersdb.NewOwnerPaymentOrdersQueries(repository)
	ownerPaymentOrdersLogic := ownerpaymentorderslogic.NewOwnerPaymentOrdersLogic(ownerPaymentOrdersQueries)
	paymentWebhooksQueries := paymentwebhooksdb.NewPaymentWebhooksQueries(repository)
	paymentWebhooksLogic := paymentwebhookslogic.NewPaymentWebhooksLogic(paymentWebhooksQueries)
	return api.New(ownerInvoicesLogic, ownerPaymentOrdersLogic, paymentWebhooksLogic)
}
