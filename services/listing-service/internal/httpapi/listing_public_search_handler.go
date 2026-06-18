package httpapi

import (
	"net/http"
	"strconv"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/listing-service/internal/repository"
)

func (api *API) handlePublicSearchListings(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filters := repository.SearchFilters{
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
	listings, err := api.repo.SearchPublished(r.Context(), filters)
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "search failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": listings, "total": len(listings)})
}

func (api *API) handlePublicListingDetail(w http.ResponseWriter, r *http.Request) {
	listing, err := api.repo.GetPublicBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, listing)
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
		parsed := parseFloat(value)
		if parsed > 0 {
			return parsed
		}
	}
	return 0
}
