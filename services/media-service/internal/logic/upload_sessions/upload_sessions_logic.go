package upload_sessions

import domain "github.com/cryptogate/realestate/services/media-service/internal/logic/media"

// UploadSessionsLogic is the independently composable logic layer for the upload_sessions API.
type UploadSessionsLogic struct {
	*domain.MediaUseCases
}

func NewUploadSessionsLogic(store domain.Store) *UploadSessionsLogic {
	return &UploadSessionsLogic{MediaUseCases: domain.NewMediaUseCases(store)}
}
