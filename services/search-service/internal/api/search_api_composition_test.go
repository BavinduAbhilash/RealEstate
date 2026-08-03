package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	provider "github.com/cryptogate/realestate/services/search-service/internal/logic/search"
)

type fakeSearchAdapter struct {
	input provider.ListingSearchInput
}

func (f *fakeSearchAdapter) SearchListings(ctx context.Context, input provider.ListingSearchInput) ([]provider.ListingSearchResult, int, error) {
	f.input = input
	return []provider.ListingSearchResult{{ID: "property-1", Slug: "home", Title: "Home", TrustScore: 80}}, 1, nil
}

func TestSearchListingsIsPublicAndParsesFilters(t *testing.T) {
	adapter := &fakeSearchAdapter{}
	mux := http.NewServeMux()
	ComposeSearchAPISlicesFromStore(adapter).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/public/search/listings?district=Colombo&price_min=1000&land_size_min=10&max_land_size_perches=40&bedrooms=3&verified_owner=true", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if adapter.input.District != "Colombo" || adapter.input.PriceMin != 1000 || adapter.input.LandSizeMin != 10 || adapter.input.LandSizeMax != 40 || adapter.input.Bedrooms != 3 || !adapter.input.VerifiedOwner {
		t.Fatalf("search input = %#v", adapter.input)
	}
}
