package httpapi

import (
	"net/http"
	"strconv"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/search-service/internal/provider"
)

type API struct {
	adapter provider.ListingSearchAdapter
}

func New(adapter provider.ListingSearchAdapter) *API {
	return &API{adapter: adapter}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/public/search/listings", api.handleSearchListings)
	mux.HandleFunc("GET /v1/public/listings", api.handleSearchListings)
}

func (api *API) handleSearchListings(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	items, total, err := api.adapter.SearchListings(r.Context(), provider.ListingSearchInput{
		District:        query.Get("district"),
		City:            query.Get("city"),
		Area:            query.Get("area"),
		PropertyType:    query.Get("property_type"),
		SaleOrRent:      query.Get("sale_or_rent"),
		PriceMin:        parseFloat(query.Get("price_min")),
		PriceMax:        parseFloat(query.Get("price_max")),
		LandSizeMin:     firstFloat(query.Get("land_size_min"), query.Get("min_land_size_perches")),
		LandSizeMax:     firstFloat(query.Get("land_size_max"), query.Get("max_land_size_perches")),
		Bedrooms:        parseInt(query.Get("bedrooms")),
		Bathrooms:       parseInt(query.Get("bathrooms")),
		AITourAvailable: query.Get("ai_tour_available") == "true",
		VerifiedOwner:   query.Get("verified_owner") == "true",
		Page:            parseInt(query.Get("page")),
		PageSize:        parseInt(query.Get("page_size")),
		Sort:            query.Get("sort"),
	})
	if err != nil {
		response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "search failed", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": total})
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
