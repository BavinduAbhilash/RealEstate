package public_listings

import domain "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"

// PublicListingsLogic is the independently composable logic layer for the public_listings API.
type PublicListingsLogic struct {
	*domain.ListingUseCases
}

func NewPublicListingsLogic(store domain.Store) *PublicListingsLogic {
	return &PublicListingsLogic{ListingUseCases: domain.NewListingUseCases(store)}
}
