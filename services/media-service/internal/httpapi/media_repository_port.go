package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/media-service/internal/repository"
)

type MediaRepository interface {
	CreateUploadSession(ctx context.Context, input repository.UploadSessionInput) (*repository.UploadSession, error)
	CreateMediaAsset(ctx context.Context, input repository.MediaAssetInput) (*repository.MediaAsset, error)
	GetOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) (*repository.MediaAsset, error)
	DeleteOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) error
}
