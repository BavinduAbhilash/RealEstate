package owner_verification

import storage "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/verification"

// OwnerVerificationQueries is the database layer owned by the owner_verification API slice.
type OwnerVerificationQueries struct {
	*storage.PostgresVerificationRepository
}

func NewOwnerVerificationQueries(repository *storage.PostgresVerificationRepository) *OwnerVerificationQueries {
	return &OwnerVerificationQueries{PostgresVerificationRepository: repository}
}
