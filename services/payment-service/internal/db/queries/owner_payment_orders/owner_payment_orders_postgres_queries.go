package owner_payment_orders

import storage "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payments"

// OwnerPaymentOrdersQueries is the database layer owned by the owner_payment_orders API slice.
type OwnerPaymentOrdersQueries struct {
	*storage.PostgresPaymentRepository
}

func NewOwnerPaymentOrdersQueries(repository *storage.PostgresPaymentRepository) *OwnerPaymentOrdersQueries {
	return &OwnerPaymentOrdersQueries{PostgresPaymentRepository: repository}
}
