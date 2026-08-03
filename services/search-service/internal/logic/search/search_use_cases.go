package search

import "context"

type ListingSearchUseCases struct{ store Store }

func NewListingSearchUseCases(store Store) *ListingSearchUseCases {
	return &ListingSearchUseCases{store: store}
}

func (s *ListingSearchUseCases) Listings(ctx context.Context, input ListingSearchInput) ([]ListingSearchResult, int, error) {
	return s.store.SearchListings(ctx, input)
}
