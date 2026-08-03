package searchadapters

import (
	"context"
	"errors"

	logic "github.com/cryptogate/realestate/services/search-service/internal/logic/search"
)

type MeilisearchAdapter struct{}
type TypesenseAdapter struct{}
type ElasticsearchAdapter struct{}

func (MeilisearchAdapter) SearchListings(ctx context.Context, input logic.ListingSearchInput) ([]logic.ListingSearchResult, int, error) {
	_ = ctx
	_ = input
	return nil, 0, errors.New("meilisearch adapter placeholder")
}

func (TypesenseAdapter) SearchListings(ctx context.Context, input logic.ListingSearchInput) ([]logic.ListingSearchResult, int, error) {
	_ = ctx
	_ = input
	return nil, 0, errors.New("typesense adapter placeholder")
}

func (ElasticsearchAdapter) SearchListings(ctx context.Context, input logic.ListingSearchInput) ([]logic.ListingSearchResult, int, error) {
	_ = ctx
	_ = input
	return nil, 0, errors.New("elasticsearch adapter placeholder")
}
