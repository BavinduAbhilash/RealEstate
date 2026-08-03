package owner_profiles

import storage "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"

// OwnerProfilesQueries is the database layer owned by the owner_profiles API slice.
type OwnerProfilesQueries struct {
	*storage.PostgresUserRepository
}

func NewOwnerProfilesQueries(repository *storage.PostgresUserRepository) *OwnerProfilesQueries {
	return &OwnerProfilesQueries{PostgresUserRepository: repository}
}
