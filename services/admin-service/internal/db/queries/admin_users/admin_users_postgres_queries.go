package admin_users

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminUsersQueries is the database layer owned by the admin_users API slice.
type AdminUsersQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminUsersQueries(repository *storage.PostgresAdminRepository) *AdminUsersQueries {
	return &AdminUsersQueries{PostgresAdminRepository: repository}
}
