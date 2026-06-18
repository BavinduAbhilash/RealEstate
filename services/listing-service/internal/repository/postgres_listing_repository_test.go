package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSearchPublishedScansPublicListing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	publishedAt := time.Now().UTC()
	rows := sqlmock.NewRows([]string{
		"id", "slug", "title", "description", "property_type", "sale_or_rent", "price_lkr",
		"bedrooms", "bathrooms", "floor_area_sqft", "land_size_perches", "ai_tour_available",
		"featured", "country", "province", "district", "city", "area", "latitude_public",
		"longitude_public", "location_privacy", "phone_verified", "email_verified",
		"owner_identity_verified", "documents_uploaded", "location_verified", "trust_ai_tour_available",
		"lawyer_reviewed", "score", "created_at", "published_at",
	}).AddRow(
		"property-1", "colombo-home", "Colombo Home", "Public text", "house", "sale", 1000.0,
		3, 2, 1500.0, 10.0, true, true, "Sri Lanka", "Western", "Colombo", "Colombo", "Borella",
		6.9, 79.8, "approximate", true, true, true, true, true, true, false, 80, publishedAt, publishedAt,
	)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT")).
		WillReturnRows(rows)

	repo := NewPostgresListingRepository(db)
	listings, err := repo.SearchPublished(context.Background(), SearchFilters{})
	if err != nil {
		t.Fatalf("search published: %v", err)
	}
	if len(listings) != 1 {
		t.Fatalf("listings len = %d", len(listings))
	}
	if listings[0].Slug != "colombo-home" || listings[0].TrustScore == nil || listings[0].TrustScore.Score != 80 {
		t.Fatalf("unexpected listing: %#v", listings[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestUpdateOwnerStatusRequiresOwnerMatch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("UPDATE listing.properties")).
		WithArgs("property-1", "owner-1", "published").
		WillReturnRows(sqlmock.NewRows([]string{"owner_user_id"}).AddRow("owner-1"))

	repo := NewPostgresListingRepository(db)
	if err := repo.UpdateOwnerStatus(context.Background(), "owner-1", "property-1", "published"); err != nil {
		t.Fatalf("update owner status: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

var _ = sql.ErrNoRows
