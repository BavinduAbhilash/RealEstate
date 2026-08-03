package buyer_profiles

import storage "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"

// BuyerProfilesQueries is the database layer owned by the buyer_profiles API slice.
type BuyerProfilesQueries struct {
	*storage.PostgresUserRepository
}

func NewBuyerProfilesQueries(repository *storage.PostgresUserRepository) *BuyerProfilesQueries {
	return &BuyerProfilesQueries{PostgresUserRepository: repository}
}
