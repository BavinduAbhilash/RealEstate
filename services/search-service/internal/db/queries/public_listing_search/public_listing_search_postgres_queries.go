package public_listing_search

import storage "github.com/cryptogate/realestate/services/search-service/internal/db/queries/listings"

// PublicListingSearchQueries is the database layer owned by the public_listing_search API slice.
type PublicListingSearchQueries struct {
	*storage.SearchAdapter
}

func NewPublicListingSearchQueries(repository *storage.SearchAdapter) *PublicListingSearchQueries {
	return &PublicListingSearchQueries{SearchAdapter: repository}
}
