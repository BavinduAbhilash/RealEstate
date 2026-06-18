package repository

import (
	"fmt"
	"strings"
)

func BuildPublishedSearchQuery(filters SearchFilters) (string, []any) {
	args := []any{}
	where := []string{"p.status = 'published'"}
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	if filters.District != "" {
		where = append(where, "lower(l.district) = lower("+addArg(filters.District)+")")
	}
	if filters.City != "" {
		where = append(where, "lower(l.city) = lower("+addArg(filters.City)+")")
	}
	if filters.Area != "" {
		where = append(where, "lower(l.area) = lower("+addArg(filters.Area)+")")
	}
	if filters.PropertyType != "" {
		where = append(where, "p.property_type = "+addArg(filters.PropertyType))
	}
	if filters.SaleOrRent != "" {
		where = append(where, "p.sale_or_rent = "+addArg(filters.SaleOrRent))
	}
	if filters.PriceMin > 0 {
		where = append(where, "p.price_lkr >= "+addArg(filters.PriceMin))
	}
	if filters.PriceMax > 0 {
		where = append(where, "p.price_lkr <= "+addArg(filters.PriceMax))
	}
	if filters.Bedrooms > 0 {
		where = append(where, "p.bedrooms >= "+addArg(filters.Bedrooms))
	}
	if filters.Bathrooms > 0 {
		where = append(where, "p.bathrooms >= "+addArg(filters.Bathrooms))
	}
	if filters.LandSizeMin > 0 {
		where = append(where, "p.land_size_perches >= "+addArg(filters.LandSizeMin))
	}
	if filters.LandSizeMax > 0 {
		where = append(where, "p.land_size_perches <= "+addArg(filters.LandSizeMax))
	}
	if filters.AITourAvailable != nil {
		where = append(where, "p.ai_tour_available = "+addArg(*filters.AITourAvailable))
	}
	if filters.VerifiedOwner {
		where = append(where, "coalesce(t.owner_identity_verified, false) = true")
	}

	orderBy := "p.featured DESC, p.created_at DESC"
	switch filters.Sort {
	case "price_low_to_high":
		orderBy = "p.featured DESC, p.price_lkr ASC NULLS LAST"
	case "price_high_to_low":
		orderBy = "p.featured DESC, p.price_lkr DESC NULLS LAST"
	case "newest":
		orderBy = "p.created_at DESC"
	}

	pageSize := filters.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	page := filters.Page
	if page <= 0 {
		page = 1
	}
	limit := addArg(pageSize)
	offset := addArg((page - 1) * pageSize)

	query := `
SELECT
	p.id,
	p.slug,
	p.title,
	p.description,
	p.property_type,
	p.sale_or_rent,
	coalesce(p.price_lkr, 0),
	coalesce(p.bedrooms, 0),
	coalesce(p.bathrooms, 0),
	coalesce(p.floor_area_sqft, 0),
	coalesce(p.land_size_perches, 0),
	coalesce(p.ai_tour_available, false),
	coalesce(p.featured, false),
	coalesce(l.country, 'Sri Lanka'),
	coalesce(l.province, ''),
	coalesce(l.district, ''),
	coalesce(l.city, ''),
	coalesce(l.area, ''),
	coalesce(l.latitude_public, 0),
	coalesce(l.longitude_public, 0),
	coalesce(l.location_privacy, 'approximate'),
	coalesce(t.phone_verified, false),
	coalesce(t.email_verified, false),
	coalesce(t.owner_identity_verified, false),
	coalesce(t.documents_uploaded, false),
	coalesce(t.location_verified, false),
	coalesce(t.ai_tour_available, false),
	coalesce(t.lawyer_reviewed, false),
	coalesce(t.score, 0),
	p.created_at,
	p.published_at
FROM listing.properties p
LEFT JOIN listing.property_locations l ON l.property_id = p.id
LEFT JOIN verification.property_trust_scores t ON t.property_id = p.id
WHERE ` + strings.Join(where, " AND ") + `
ORDER BY ` + orderBy + `
LIMIT ` + limit + ` OFFSET ` + offset

	return query, args
}
