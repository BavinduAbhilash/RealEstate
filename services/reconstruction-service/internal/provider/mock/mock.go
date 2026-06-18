package mock

import (
	"context"
	"fmt"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type Provider struct{}

func (Provider) CreateJob(ctx context.Context, input provider.CreateReconstructionJobInput) (*provider.ReconstructionJob, error) {
	_ = ctx
	return &provider.ReconstructionJob{
		ProviderName:  "mock",
		ProviderJobID: fmt.Sprintf("mock-reconstruction-%s", input.TourJobID),
		Status:        "completed",
	}, nil
}

func (Provider) GetJobStatus(ctx context.Context, providerJobID string) (*provider.ReconstructionJobStatus, error) {
	_ = ctx
	return &provider.ReconstructionJobStatus{
		ProviderJobID: providerJobID,
		Status:        "completed",
		Progress:      100,
	}, nil
}

func (Provider) GetAssets(ctx context.Context, providerJobID string) (*provider.ReconstructionAssets, error) {
	_ = ctx
	return &provider.ReconstructionAssets{
		ProviderJobID: providerJobID,
		Assets: []provider.ReconstructionAsset{
			{Type: "gaussian_splat", Format: "splat", SourceURL: "mock://assets/model.splat", SizeBytes: 1024},
			{Type: "thumbnail", Format: "jpg", SourceURL: "mock://assets/thumb.jpg", SizeBytes: 256},
		},
	}, nil
}

func (Provider) CancelJob(ctx context.Context, providerJobID string) error {
	_, _ = ctx, providerJobID
	return nil
}

func (Provider) DeleteAssets(ctx context.Context, providerJobID string) error {
	_, _ = ctx, providerJobID
	return nil
}
