package composition

import (
	api "github.com/cryptogate/realestate/services/media-service/internal/api"
	storage "github.com/cryptogate/realestate/services/media-service/internal/db/queries/media"
	mediaassetsdb "github.com/cryptogate/realestate/services/media-service/internal/db/queries/media_assets"
	uploadsessionsdb "github.com/cryptogate/realestate/services/media-service/internal/db/queries/upload_sessions"
	mediaassetslogic "github.com/cryptogate/realestate/services/media-service/internal/logic/media_assets"
	uploadsessionslogic "github.com/cryptogate/realestate/services/media-service/internal/logic/upload_sessions"
)

// ComposeMediaAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeMediaAPISlices(repository *storage.PostgresMediaRepository) *api.API {
	mediaAssetsQueries := mediaassetsdb.NewMediaAssetsQueries(repository)
	mediaAssetsLogic := mediaassetslogic.NewMediaAssetsLogic(mediaAssetsQueries)
	uploadSessionsQueries := uploadsessionsdb.NewUploadSessionsQueries(repository)
	uploadSessionsLogic := uploadsessionslogic.NewUploadSessionsLogic(uploadSessionsQueries)
	return api.New(mediaAssetsLogic, uploadSessionsLogic)
}
