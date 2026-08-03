package public_trust_scores

import domain "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"

// PublicTrustScoresLogic is the independently composable logic layer for the public_trust_scores API.
type PublicTrustScoresLogic struct {
	*domain.VerificationUseCases
}

func NewPublicTrustScoresLogic(store domain.Store) *PublicTrustScoresLogic {
	return &PublicTrustScoresLogic{VerificationUseCases: domain.NewVerificationUseCases(store)}
}
