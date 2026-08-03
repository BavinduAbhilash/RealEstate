package owner_listings

import domain "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"

// OwnerListingsLogic is the independently composable logic layer for the owner_listings API.
type OwnerListingsLogic struct {
	*domain.ListingUseCases
}

func NewOwnerListingsLogic(store domain.Store) *OwnerListingsLogic {
	return &OwnerListingsLogic{ListingUseCases: domain.NewListingUseCases(store)}
}
