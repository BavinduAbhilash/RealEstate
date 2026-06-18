package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/cryptogate/realestate/services/search-service/internal/provider"
)

type SearchAdapter struct {
	db *sql.DB
}

func New(db *sql.DB) *SearchAdapter {
	return &SearchAdapter{db: db}
}

func (a *SearchAdapter) SearchListings(ctx context.Context, input provider.ListingSearchInput) ([]provider.ListingSearchResult, int, error) {
	query, args := buildSearchQuery(input)
	rows, err := a.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("search listings: %w", err)
	}
	defer rows.Close()

	items := []provider.ListingSearchResult{}
	total := 0
	for rows.Next() {
		var item provider.ListingSearchResult
		if err := rows.Scan(&item.ID, &item.Slug, &item.Title, &item.PriceLKR, &item.District, &item.City, &item.Area,
			&item.AITourAvailable, &item.TrustScore, &total); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func buildSearchQuery(input provider.ListingSearchInput) (string, []any) {
	args := []any{}
	where := []string{"p.status = 'published'"}
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	if input.District != "" {
		where = append(where, "lower(l.district) = lower("+addArg(input.District)+")")
	}
	if input.City != "" {
		where = append(where, "lower(l.city) = lower("+addArg(input.City)+")")
	}
	if input.Area != "" {
		where = append(where, "lower(l.area) = lower("+addArg(input.Area)+")")
	}
	if input.PropertyType != "" {
		where = append(where, "p.property_type = "+addArg(input.PropertyType))
	}
	if input.SaleOrRent != "" {
		where = append(where, "p.sale_or_rent = "+addArg(input.SaleOrRent))
	}
	if input.PriceMin > 0 {
		where = append(where, "p.price_lkr >= "+addArg(input.PriceMin))
	}
	if input.PriceMax > 0 {
		where = append(where, "p.price_lkr <= "+addArg(input.PriceMax))
	}
	if input.LandSizeMin > 0 {
		where = append(where, "p.land_size_perches >= "+addArg(input.LandSizeMin))
	}
	if input.LandSizeMax > 0 {
		where = append(where, "p.land_size_perches <= "+addArg(input.LandSizeMax))
	}
	if input.Bedrooms > 0 {
		where = append(where, "p.bedrooms >= "+addArg(input.Bedrooms))
	}
	if input.Bathrooms > 0 {
		where = append(where, "p.bathrooms >= "+addArg(input.Bathrooms))
	}
	if input.AITourAvailable {
		where = append(where, "p.ai_tour_available = true")
	}
	if input.VerifiedOwner {
		where = append(where, "coalesce(t.owner_identity_verified, false) = true")
	}

	orderBy := "p.created_at DESC"
	switch input.Sort {
	case "price_low_to_high":
		orderBy = "p.price_lkr ASC NULLS LAST"
	case "price_high_to_low":
		orderBy = "p.price_lkr DESC NULLS LAST"
	}

	pageSize := input.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	page := input.Page
	if page <= 0 {
		page = 1
	}
	limit := addArg(pageSize)
	offset := addArg((page - 1) * pageSize)

	query := `
SELECT
	p.id::text,
	p.slug,
	p.title,
	coalesce(p.price_lkr, 0)::float8,
	coalesce(l.district, ''),
	coalesce(l.city, ''),
	coalesce(l.area, ''),
	coalesce(p.ai_tour_available, false),
	coalesce(t.score, 0),
	count(*) OVER() AS total
FROM listing.properties p
LEFT JOIN listing.property_locations l ON l.property_id = p.id
LEFT JOIN verification.property_trust_scores t ON t.property_id = p.id
WHERE ` + strings.Join(where, " AND ") + `
ORDER BY ` + orderBy + `
LIMIT ` + limit + ` OFFSET ` + offset

	return query, args
}
