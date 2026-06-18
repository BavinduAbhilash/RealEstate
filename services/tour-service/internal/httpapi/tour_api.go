package httpapi

import "net/http"

type API struct {
	repo TourJobRepository
}

func New(repo TourJobRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/listings/{id}/tour-jobs", api.handleOwnerCreateTourJob)
	mux.HandleFunc("POST /v1/owner/listings/{id}/tour-jobs", api.handleOwnerCreateTourJob)
	mux.HandleFunc("GET /v1/owner/tour-jobs/{id}", api.handleOwnerGetTourJob)
	mux.HandleFunc("POST /v1/owner/tour-jobs/{id}/cancel", api.handleOwnerCancelTourJob)
	mux.HandleFunc("POST /v1/owner/tours/{id}/publish", api.handleOwnerPublishTour)
	mux.HandleFunc("GET /v1/public/tours/{slug}", api.handlePublicTour)
	mux.HandleFunc("GET /v1/public/tours/{slug}/manifest", api.handlePublicTourManifest)
}
