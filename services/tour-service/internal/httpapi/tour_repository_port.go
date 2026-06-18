package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/tour-service/internal/repository"
)

type TourJobRepository interface {
	CreateTourJob(ctx context.Context, input repository.CreateTourJobInput) (*repository.TourJob, error)
	GetOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*repository.TourJob, error)
	CancelOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*repository.TourJob, error)
	GetPublishedTourBySlug(ctx context.Context, slug string) (*repository.PublicTour, error)
	PublishOwnerTour(ctx context.Context, ownerUserID string, tourID string) (*repository.PublicTour, error)
}
