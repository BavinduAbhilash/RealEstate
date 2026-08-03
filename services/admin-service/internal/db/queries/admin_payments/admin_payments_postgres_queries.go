package admin_payments

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminPaymentsQueries is the database layer owned by the admin_payments API slice.
type AdminPaymentsQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminPaymentsQueries(repository *storage.PostgresAdminRepository) *AdminPaymentsQueries {
	return &AdminPaymentsQueries{PostgresAdminRepository: repository}
}
