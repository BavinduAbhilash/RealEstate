package admin_verification

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminVerificationLogic is the independently composable logic layer for the admin_verification API.
type AdminVerificationLogic struct {
	*domain.AdminUseCases
}

func NewAdminVerificationLogic(store domain.Store) *AdminVerificationLogic {
	return &AdminVerificationLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
