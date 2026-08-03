package admin_listings

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminListingsQueries is the database layer owned by the admin_listings API slice.
type AdminListingsQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminListingsQueries(repository *storage.PostgresAdminRepository) *AdminListingsQueries {
	return &AdminListingsQueries{PostgresAdminRepository: repository}
}
