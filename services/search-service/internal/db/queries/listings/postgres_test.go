package listingdb

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	logic "github.com/cryptogate/realestate/services/search-service/internal/logic/search"
)

func TestSearchListingsReturnsTrustScoreAndTotal(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("FROM listing.properties p")).
		WithArgs(20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "slug", "title", "price_lkr", "district", "city", "area", "ai_tour_available", "trust_score", "total"}).
			AddRow("property-1", "home", "Home", 15000000.0, "Colombo", "Colombo", "Bambalapitiya", true, 85, 1))

	items, total, err := New(db).SearchListings(context.Background(), logic.ListingSearchInput{})
	if err != nil {
		t.Fatalf("search listings: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].TrustScore != 85 || !items[0].AITourAvailable {
		t.Fatalf("items=%#v total=%d", items, total)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
