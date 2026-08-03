package media_assets

import domain "github.com/cryptogate/realestate/services/media-service/internal/logic/media"

// MediaAssetsLogic is the independently composable logic layer for the media_assets API.
type MediaAssetsLogic struct {
	*domain.MediaUseCases
}

func NewMediaAssetsLogic(store domain.Store) *MediaAssetsLogic {
	return &MediaAssetsLogic{MediaUseCases: domain.NewMediaUseCases(store)}
}
