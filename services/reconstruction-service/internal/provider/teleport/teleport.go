package teleport

import (
	"context"
	"errors"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type Provider struct {
	APIKey  string
	BaseURL string
}

func (p Provider) CreateJob(ctx context.Context, input provider.CreateReconstructionJobInput) (*provider.ReconstructionJob, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("teleport reconstruction provider is not configured yet")
}

func (p Provider) GetJobStatus(ctx context.Context, providerJobID string) (*provider.ReconstructionJobStatus, error) {
	_, _, _ = ctx, providerJobID, p
	return nil, errors.New("teleport reconstruction provider is not configured yet")
}

func (p Provider) GetAssets(ctx context.Context, providerJobID string) (*provider.ReconstructionAssets, error) {
	_, _, _ = ctx, providerJobID, p
	return nil, errors.New("teleport reconstruction provider is not configured yet")
}

func (p Provider) CancelJob(ctx context.Context, providerJobID string) error {
	_, _, _ = ctx, providerJobID, p
	return errors.New("teleport reconstruction provider is not configured yet")
}

func (p Provider) DeleteAssets(ctx context.Context, providerJobID string) error {
	_, _, _ = ctx, providerJobID, p
	return errors.New("teleport reconstruction provider is not configured yet")
}
