package owner_listings

import storage "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/listings"

// OwnerListingsQueries is the database layer owned by the owner_listings API slice.
type OwnerListingsQueries struct {
	*storage.PostgresListingRepository
}

func NewOwnerListingsQueries(repository *storage.PostgresListingRepository) *OwnerListingsQueries {
	return &OwnerListingsQueries{PostgresListingRepository: repository}
}
