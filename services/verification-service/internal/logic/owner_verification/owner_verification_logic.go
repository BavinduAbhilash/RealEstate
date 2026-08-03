package owner_verification

import domain "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"

// OwnerVerificationLogic is the independently composable logic layer for the owner_verification API.
type OwnerVerificationLogic struct {
	*domain.VerificationUseCases
}

func NewOwnerVerificationLogic(store domain.Store) *OwnerVerificationLogic {
	return &OwnerVerificationLogic{VerificationUseCases: domain.NewVerificationUseCases(store)}
}
