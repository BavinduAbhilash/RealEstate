package provider

import "context"

type CreateReconstructionJobInput struct {
	TourJobID     string
	PropertyID    string
	VideoAssetURL string
	CallbackURL   string
	Metadata      map[string]string
}

type ReconstructionJob struct {
	ProviderName  string
	ProviderJobID string
	Status        string
}

type ReconstructionJobStatus struct {
	ProviderJobID string
	Status        string
	Progress      int
	ErrorMessage  string
}

type ReconstructionAssets struct {
	ProviderJobID string
	Assets        []ReconstructionAsset
}

type ReconstructionAsset struct {
	Type      string
	Format    string
	SourceURL string
	SizeBytes int64
}

type ReconstructionProvider interface {
	CreateJob(ctx context.Context, input CreateReconstructionJobInput) (*ReconstructionJob, error)
	GetJobStatus(ctx context.Context, providerJobID string) (*ReconstructionJobStatus, error)
	GetAssets(ctx context.Context, providerJobID string) (*ReconstructionAssets, error)
	CancelJob(ctx context.Context, providerJobID string) error
	DeleteAssets(ctx context.Context, providerJobID string) error
}
