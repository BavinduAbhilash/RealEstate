package api

import (
	assethandlers "github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/handlers"
	assetroutes "github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/routes"
	uploadhandlers "github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/handlers"
	uploadroutes "github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/routes"
	logic "github.com/cryptogate/realestate/services/media-service/internal/logic/media"
	"net/http"
)

type API struct {
	assets  *assethandlers.Handler
	uploads *uploadhandlers.Handler
}

func New(store logic.Store) *API {
	service := logic.NewService(store)
	return &API{assets: assethandlers.New(service), uploads: uploadhandlers.New(service)}
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	uploadroutes.Register(mux, a.uploads)
	assetroutes.Register(mux, a.assets)
}
