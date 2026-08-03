package admin_verification

import domain "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"

// AdminVerificationLogic is the independently composable logic layer for the admin_verification API.
type AdminVerificationLogic struct {
	*domain.VerificationUseCases
}

func NewAdminVerificationLogic(store domain.Store) *AdminVerificationLogic {
	return &AdminVerificationLogic{VerificationUseCases: domain.NewVerificationUseCases(store)}
}
