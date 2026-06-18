package httpapi

import "net/http"

type API struct {
	repo WalkingRepository
}

func New(repo WalkingRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/owner/tours/{id}/nodes", api.handleOwnerListTourGraph)
	mux.HandleFunc("POST /v1/owner/tours/{id}/nodes", api.handleOwnerCreateTourNode)
	mux.HandleFunc("PATCH /v1/owner/tours/{id}/nodes/{nodeId}", api.handleOwnerUpdateTourNode)
	mux.HandleFunc("DELETE /v1/owner/tours/{id}/nodes/{nodeId}", api.handleOwnerDeleteTourNode)
	mux.HandleFunc("POST /v1/owner/tours/{id}/edges", api.handleOwnerCreateTourEdge)
	mux.HandleFunc("DELETE /v1/owner/tours/{id}/edges/{edgeId}", api.handleOwnerDeleteTourEdge)
}
