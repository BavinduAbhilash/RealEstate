package public_listing_search

import domain "github.com/cryptogate/realestate/services/search-service/internal/logic/search"

// PublicListingSearchLogic is the independently composable logic layer for the public_listing_search API.
type PublicListingSearchLogic struct {
	*domain.ListingSearchUseCases
}

func NewPublicListingSearchLogic(store domain.Store) *PublicListingSearchLogic {
	return &PublicListingSearchLogic{ListingSearchUseCases: domain.NewListingSearchUseCases(store)}
}
