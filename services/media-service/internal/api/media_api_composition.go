package api

import (
	assethandlers "github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/handlers"
	assetroutes "github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/routes"
	uploadhandlers "github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/handlers"
	uploadroutes "github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/routes"
	domain "github.com/cryptogate/realestate/services/media-service/internal/logic/media"
	assetlogic "github.com/cryptogate/realestate/services/media-service/internal/logic/media_assets"
	uploadlogic "github.com/cryptogate/realestate/services/media-service/internal/logic/upload_sessions"
	"net/http"
)

type API struct {
	assets  *assethandlers.Handler
	uploads *uploadhandlers.Handler
}

func New(assets *assetlogic.MediaAssetsLogic, uploads *uploadlogic.UploadSessionsLogic) *API {
	return &API{assets: assethandlers.New(assets), uploads: uploadhandlers.New(uploads)}
}
func ComposeMediaAPISlicesFromStore(store domain.Store) *API {
	return New(assetlogic.NewMediaAssetsLogic(store), uploadlogic.NewUploadSessionsLogic(store))
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	uploadroutes.Register(mux, a.uploads)
	assetroutes.Register(mux, a.assets)
}
