package public_trust_scores

import storage "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/verification"

// PublicTrustScoresQueries is the database layer owned by the public_trust_scores API slice.
type PublicTrustScoresQueries struct {
	*storage.PostgresVerificationRepository
}

func NewPublicTrustScoresQueries(repository *storage.PostgresVerificationRepository) *PublicTrustScoresQueries {
	return &PublicTrustScoresQueries{PostgresVerificationRepository: repository}
}
