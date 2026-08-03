package owner_payment_orders

import domain "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"

// OwnerPaymentOrdersLogic is the independently composable logic layer for the owner_payment_orders API.
type OwnerPaymentOrdersLogic struct {
	*domain.PaymentUseCases
}

func NewOwnerPaymentOrdersLogic(store domain.Store) *OwnerPaymentOrdersLogic {
	return &OwnerPaymentOrdersLogic{PaymentUseCases: domain.NewPaymentUseCases(store)}
}
