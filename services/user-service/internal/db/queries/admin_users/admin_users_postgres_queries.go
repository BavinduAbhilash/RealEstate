package admin_users

import storage "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"

// AdminUsersQueries is the database layer owned by the admin_users API slice.
type AdminUsersQueries struct {
	*storage.PostgresUserRepository
}

func NewAdminUsersQueries(repository *storage.PostgresUserRepository) *AdminUsersQueries {
	return &AdminUsersQueries{PostgresUserRepository: repository}
}
