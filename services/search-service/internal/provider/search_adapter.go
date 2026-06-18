package provider

import "context"

type ListingSearchInput struct {
	District        string
	City            string
	Area            string
	PropertyType    string
	SaleOrRent      string
	PriceMin        float64
	PriceMax        float64
	LandSizeMin     float64
	LandSizeMax     float64
	Bedrooms        int
	Bathrooms       int
	AITourAvailable bool
	VerifiedOwner   bool
	Page            int
	PageSize        int
	Sort            string
}

type ListingSearchResult struct {
	ID              string
	Slug            string
	Title           string
	PriceLKR        float64
	District        string
	City            string
	Area            string
	AITourAvailable bool
	TrustScore      int
}

type ListingSearchAdapter interface {
	SearchListings(ctx context.Context, input ListingSearchInput) ([]ListingSearchResult, int, error)
}
