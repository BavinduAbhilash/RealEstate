package admin_verification

import storage "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/verification"

// AdminVerificationQueries is the database layer owned by the admin_verification API slice.
type AdminVerificationQueries struct {
	*storage.PostgresVerificationRepository
}

func NewAdminVerificationQueries(repository *storage.PostgresVerificationRepository) *AdminVerificationQueries {
	return &AdminVerificationQueries{PostgresVerificationRepository: repository}
}
