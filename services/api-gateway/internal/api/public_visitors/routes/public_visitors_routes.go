package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/handlers"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.PublicVisitorsHandlers) []routepolicy.Route {
	cache := "public, max-age=30, stale-while-revalidate=60"
	items := []routepolicy.Route{routepolicy.New("public.listings.list", http.MethodGet, "/v1/public/listings", "search-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Listings), routepolicy.New("public.listings.search", http.MethodGet, "/v1/public/search/listings", "search-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Listings), routepolicy.New("public.listings.detail", http.MethodGet, "/v1/public/listings/{slug}", "listing-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Listing), routepolicy.New("public.listings.trust", http.MethodGet, "/v1/public/listings/{id}/trust-score", "verification-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Trust), routepolicy.New("public.tours.detail", http.MethodGet, "/v1/public/tours/{slug}", "tour-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Tour), routepolicy.New("public.tours.manifest", http.MethodGet, "/v1/public/tours/{slug}/manifest", "tour-service", routepolicy.AuthPublic, routepolicy.TrafficPublicRead, h.Manifest), routepolicy.New("public.leads.create", http.MethodPost, "/v1/public/listings/{id}/leads", "lead-service", routepolicy.AuthPublic, routepolicy.TrafficPublicWrite, h.Lead), routepolicy.New("public.analytics.create", http.MethodPost, "/v1/public/analytics/events", "analytics-service", routepolicy.AuthPublic, routepolicy.TrafficPublicWrite, h.Analytics)}
	for i := range items {
		if items[i].Method == http.MethodGet {
			items[i].CacheControl = cache
		}
	}
	return items
}
