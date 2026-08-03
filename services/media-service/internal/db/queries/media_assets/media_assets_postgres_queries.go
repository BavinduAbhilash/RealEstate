package media_assets

import storage "github.com/cryptogate/realestate/services/media-service/internal/db/queries/media"

// MediaAssetsQueries is the database layer owned by the media_assets API slice.
type MediaAssetsQueries struct {
	*storage.PostgresMediaRepository
}

func NewMediaAssetsQueries(repository *storage.PostgresMediaRepository) *MediaAssetsQueries {
	return &MediaAssetsQueries{PostgresMediaRepository: repository}
}
