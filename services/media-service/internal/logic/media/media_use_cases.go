package media

import "context"

type Store interface {
	CreateUploadSession(context.Context, UploadSessionInput) (*UploadSession, error)
	CreateMediaAsset(context.Context, MediaAssetInput) (*MediaAsset, error)
	GetOwnerMediaAsset(context.Context, string, string) (*MediaAsset, error)
	DeleteOwnerMediaAsset(context.Context, string, string) error
}
type MediaUseCases struct{ store Store }

func NewMediaUseCases(store Store) *MediaUseCases { return &MediaUseCases{store: store} }
func (s *MediaUseCases) CreateUploadSession(ctx context.Context, input UploadSessionInput) (*UploadSession, error) {
	return s.store.CreateUploadSession(ctx, input)
}
func (s *MediaUseCases) CreateMediaAsset(ctx context.Context, input MediaAssetInput) (*MediaAsset, error) {
	return s.store.CreateMediaAsset(ctx, input)
}
func (s *MediaUseCases) GetOwnerMediaAsset(ctx context.Context, ownerID, assetID string) (*MediaAsset, error) {
	return s.store.GetOwnerMediaAsset(ctx, ownerID, assetID)
}
func (s *MediaUseCases) DeleteOwnerMediaAsset(ctx context.Context, ownerID, assetID string) error {
	return s.store.DeleteOwnerMediaAsset(ctx, ownerID, assetID)
}
