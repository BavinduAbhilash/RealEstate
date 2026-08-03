package auth_users

import storage "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"

// AuthUsersQueries is the database layer owned by the auth_users API slice.
type AuthUsersQueries struct {
	*storage.PostgresUserRepository
}

func NewAuthUsersQueries(repository *storage.PostgresUserRepository) *AuthUsersQueries {
	return &AuthUsersQueries{PostgresUserRepository: repository}
}
