package admin_payments

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminPaymentsLogic is the independently composable logic layer for the admin_payments API.
type AdminPaymentsLogic struct {
	*domain.AdminUseCases
}

func NewAdminPaymentsLogic(store domain.Store) *AdminPaymentsLogic {
	return &AdminPaymentsLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
