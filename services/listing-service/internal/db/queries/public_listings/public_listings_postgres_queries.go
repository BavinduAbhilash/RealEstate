package public_listings

import storage "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/listings"

// PublicListingsQueries is the database layer owned by the public_listings API slice.
type PublicListingsQueries struct {
	*storage.PostgresListingRepository
}

func NewPublicListingsQueries(repository *storage.PostgresListingRepository) *PublicListingsQueries {
	return &PublicListingsQueries{PostgresListingRepository: repository}
}
