package httpapi

import "net/http"

type API struct {
	repo MediaRepository
}

func New(repo MediaRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/media/upload-session", api.handleCreateUploadSession)
	mux.HandleFunc("POST /v1/media/upload-sessions", api.handleCreateUploadSession)
	mux.HandleFunc("POST /v1/media/assets", api.handleCreateMediaAsset)
	mux.HandleFunc("POST /v1/media/complete-upload", api.handleCreateMediaAsset)
	mux.HandleFunc("GET /v1/media/{id}", api.handleGetOwnerMediaAsset)
	mux.HandleFunc("DELETE /v1/media/{id}", api.handleDeleteOwnerMediaAsset)
	mux.HandleFunc("POST /v1/owner/media/upload-session", api.handleCreateUploadSession)
	mux.HandleFunc("POST /v1/owner/media/upload-sessions", api.handleCreateUploadSession)
	mux.HandleFunc("POST /v1/owner/media/assets", api.handleCreateMediaAsset)
	mux.HandleFunc("POST /v1/owner/media/complete-upload", api.handleCreateMediaAsset)
	mux.HandleFunc("GET /v1/owner/media/{id}", api.handleGetOwnerMediaAsset)
	mux.HandleFunc("GET /v1/owner/media/assets/{id}", api.handleGetOwnerMediaAsset)
	mux.HandleFunc("DELETE /v1/owner/media/{id}", api.handleDeleteOwnerMediaAsset)
}
