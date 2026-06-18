package repository

import (
	"strings"
	"testing"
)

func TestBuildPublishedSearchQueryFiltersPublishedAndExcludesPrivateLocation(t *testing.T) {
	available := true
	query, args := BuildPublishedSearchQuery(SearchFilters{
		District:        "Colombo",
		City:            "Colombo",
		PropertyType:    "house",
		PriceMin:        1000,
		PriceMax:        2000,
		AITourAvailable: &available,
		VerifiedOwner:   true,
		Sort:            "price_low_to_high",
		Page:            2,
		PageSize:        10,
	})

	lower := strings.ToLower(query)
	if !strings.Contains(lower, "p.status = 'published'") {
		t.Fatalf("query does not require published status: %s", query)
	}
	if strings.Contains(lower, "address_private") || strings.Contains(lower, "latitude_private") || strings.Contains(lower, "longitude_private") {
		t.Fatalf("public search query leaked private location columns: %s", query)
	}
	if !strings.Contains(lower, "owner_identity_verified") {
		t.Fatalf("query does not include verified owner filter: %s", query)
	}
	if len(args) != 8 {
		t.Fatalf("args length = %d, want 8: %#v", len(args), args)
	}
}
