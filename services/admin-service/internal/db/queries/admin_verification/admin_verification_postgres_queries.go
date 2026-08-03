package admin_verification

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminVerificationQueries is the database layer owned by the admin_verification API slice.
type AdminVerificationQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminVerificationQueries(repository *storage.PostgresAdminRepository) *AdminVerificationQueries {
	return &AdminVerificationQueries{PostgresAdminRepository: repository}
}
