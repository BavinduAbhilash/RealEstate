package dto

import (
	"net/url"
	"strconv"

	listinglogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"
)

func SearchFilters(query url.Values) listinglogic.SearchFilters {
	filters := listinglogic.SearchFilters{
		District:      query.Get("district"),
		City:          query.Get("city"),
		Area:          query.Get("area"),
		PropertyType:  query.Get("property_type"),
		SaleOrRent:    query.Get("sale_or_rent"),
		PriceMin:      parseFloat(query.Get("price_min")),
		PriceMax:      parseFloat(query.Get("price_max")),
		Bedrooms:      parseInt(query.Get("bedrooms")),
		Bathrooms:     parseInt(query.Get("bathrooms")),
		LandSizeMin:   firstFloat(query.Get("land_size_min"), query.Get("min_land_size_perches")),
		LandSizeMax:   firstFloat(query.Get("land_size_max"), query.Get("max_land_size_perches")),
		VerifiedOwner: query.Get("verified_owner") == "true",
		Sort:          query.Get("sort"),
		Page:          parseInt(query.Get("page")),
		PageSize:      parseInt(query.Get("page_size")),
	}
	if raw := query.Get("ai_tour_available"); raw != "" {
		value := raw == "true"
		filters.AITourAvailable = &value
	}
	return filters
}

func parseInt(raw string) int {
	value, _ := strconv.Atoi(raw)
	return value
}

func parseFloat(raw string) float64 {
	value, _ := strconv.ParseFloat(raw, 64)
	return value
}

func firstFloat(values ...string) float64 {
	for _, value := range values {
		if parsed := parseFloat(value); parsed > 0 {
			return parsed
		}
	}
	return 0
}
