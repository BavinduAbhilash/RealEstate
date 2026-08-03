package owner_invoices

import storage "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payments"

// OwnerInvoicesQueries is the database layer owned by the owner_invoices API slice.
type OwnerInvoicesQueries struct {
	*storage.PostgresPaymentRepository
}

func NewOwnerInvoicesQueries(repository *storage.PostgresPaymentRepository) *OwnerInvoicesQueries {
	return &OwnerInvoicesQueries{PostgresPaymentRepository: repository}
}
