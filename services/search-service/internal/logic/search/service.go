package search

import "context"

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) Listings(ctx context.Context, input ListingSearchInput) ([]ListingSearchResult, int, error) {
	return s.store.SearchListings(ctx, input)
}
