package httpapi

import "net/http"

type API struct {
	repo ListingRepository
}

func New(repo ListingRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/public/listings", api.handlePublicSearchListings)
	mux.HandleFunc("GET /v1/public/search/listings", api.handlePublicSearchListings)
	mux.HandleFunc("GET /v1/public/listings/{slug}", api.handlePublicListingDetail)
	mux.HandleFunc("POST /v1/listings", api.handleOwnerCreateListing)
	mux.HandleFunc("GET /v1/listings", api.handleOwnerListListings)
	mux.HandleFunc("GET /v1/listings/{id}", api.handleOwnerGetListing)
	mux.HandleFunc("PATCH /v1/listings/{id}", api.handleOwnerUpdateListing)
	mux.HandleFunc("DELETE /v1/listings/{id}", api.handleOwnerDeleteDraftListing)
	mux.HandleFunc("POST /v1/listings/{id}/submit-review", api.handleOwnerSubmitReview)
	mux.HandleFunc("POST /v1/listings/{id}/publish", api.handleOwnerPublishListing)
	mux.HandleFunc("POST /v1/listings/{id}/unpublish", api.handleOwnerUnpublishListing)
	mux.HandleFunc("POST /v1/owner/listings", api.handleOwnerCreateListing)
	mux.HandleFunc("GET /v1/owner/listings", api.handleOwnerListListings)
	mux.HandleFunc("GET /v1/owner/listings/{id}", api.handleOwnerGetListing)
	mux.HandleFunc("PATCH /v1/owner/listings/{id}", api.handleOwnerUpdateListing)
	mux.HandleFunc("DELETE /v1/owner/listings/{id}", api.handleOwnerDeleteDraftListing)
	mux.HandleFunc("POST /v1/owner/listings/{id}/submit-review", api.handleOwnerSubmitReview)
	mux.HandleFunc("POST /v1/owner/listings/{id}/publish", api.handleOwnerPublishListing)
	mux.HandleFunc("POST /v1/owner/listings/{id}/unpublish", api.handleOwnerUnpublishListing)
}
