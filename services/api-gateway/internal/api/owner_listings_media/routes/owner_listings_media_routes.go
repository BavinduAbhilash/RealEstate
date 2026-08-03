package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/handlers"
	p "github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.OwnerListingsMediaHandlers) []p.Route {
	return []p.Route{write("owner.listings.create", http.MethodPost, "/v1/owner/listings", "listing-service", h.CreateListing), read("owner.listings.list", "/v1/owner/listings", "listing-service", h.ListListings), read("owner.listings.detail", "/v1/owner/listings/{id}", "listing-service", h.GetListing), write("owner.listings.update", http.MethodPatch, "/v1/owner/listings/{id}", "listing-service", h.UpdateListing), write("owner.listings.submit-review", http.MethodPost, "/v1/owner/listings/{id}/submit-review", "listing-service", h.SubmitReview), write("owner.listings.publish", http.MethodPost, "/v1/owner/listings/{id}/publish", "listing-service", h.Publish), write("owner.listings.unpublish", http.MethodPost, "/v1/owner/listings/{id}/unpublish", "listing-service", h.Unpublish), write("owner.media.upload-session", http.MethodPost, "/v1/owner/media/upload-sessions", "media-service", h.UploadSession), write("owner.media.assets.create", http.MethodPost, "/v1/owner/media/assets", "media-service", h.CreateAsset), write("owner.listings.media.create", http.MethodPost, "/v1/owner/listings/{id}/media", "media-service", h.AttachMedia), read("owner.media.assets.detail", "/v1/owner/media/assets/{id}", "media-service", h.GetAsset)}
}
func read(name, path, owner string, h http.HandlerFunc) p.Route {
	return p.New(name, http.MethodGet, path, owner, p.AuthOwner, p.TrafficOwnerRead, h)
}
func write(name, method, path, owner string, h http.HandlerFunc) p.Route {
	r := p.New(name, method, path, owner, p.AuthOwner, p.TrafficOwnerWrite, h)
	r.IdempotencyRequired = true
	return r
}
