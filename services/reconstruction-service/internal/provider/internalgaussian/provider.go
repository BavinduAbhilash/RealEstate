package internalgaussian

import (
	"context"
	"errors"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type Provider struct{}

func (Provider) CreateJob(ctx context.Context, input provider.CreateReconstructionJobInput) (*provider.ReconstructionJob, error) {
	_, _ = ctx, input
	return nil, errors.New("internal Gaussian Splat provider is a future placeholder")
}

func (Provider) GetJobStatus(ctx context.Context, providerJobID string) (*provider.ReconstructionJobStatus, error) {
	_, _ = ctx, providerJobID
	return nil, errors.New("internal Gaussian Splat provider is a future placeholder")
}

func (Provider) GetAssets(ctx context.Context, providerJobID string) (*provider.ReconstructionAssets, error) {
	_, _ = ctx, providerJobID
	return nil, errors.New("internal Gaussian Splat provider is a future placeholder")
}

func (Provider) CancelJob(ctx context.Context, providerJobID string) error {
	_, _ = ctx, providerJobID
	return errors.New("internal Gaussian Splat provider is a future placeholder")
}

func (Provider) DeleteAssets(ctx context.Context, providerJobID string) error {
	_, _ = ctx, providerJobID
	return errors.New("internal Gaussian Splat provider is a future placeholder")
}
