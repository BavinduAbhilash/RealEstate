package owner_invoices

import domain "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"

// OwnerInvoicesLogic is the independently composable logic layer for the owner_invoices API.
type OwnerInvoicesLogic struct {
	*domain.PaymentUseCases
}

func NewOwnerInvoicesLogic(store domain.Store) *OwnerInvoicesLogic {
	return &OwnerInvoicesLogic{PaymentUseCases: domain.NewPaymentUseCases(store)}
}
