package tours

import (
	"context"
	"database/sql"
	"errors"
)

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

type Store interface {
	CreateTourJob(context.Context, CreateTourJobInput) (*TourJob, error)
	GetOwnerTourJob(context.Context, string, string) (*TourJob, error)
	CancelOwnerTourJob(context.Context, string, string) (*TourJob, error)
	GetPublishedTourBySlug(context.Context, string) (*PublicTour, error)
	PublishOwnerTour(context.Context, string, string) (*PublicTour, error)
}
type TourUseCases struct{ store Store }

func NewTourUseCases(store Store) *TourUseCases { return &TourUseCases{store: store} }
func (s *TourUseCases) CreateTourJob(ctx context.Context, input CreateTourJobInput) (*TourJob, error) {
	return s.store.CreateTourJob(ctx, input)
}
func (s *TourUseCases) GetOwnerTourJob(ctx context.Context, ownerID, jobID string) (*TourJob, error) {
	return s.store.GetOwnerTourJob(ctx, ownerID, jobID)
}
func (s *TourUseCases) CancelOwnerTourJob(ctx context.Context, ownerID, jobID string) (*TourJob, error) {
	return s.store.CancelOwnerTourJob(ctx, ownerID, jobID)
}
func (s *TourUseCases) GetPublishedTourBySlug(ctx context.Context, slug string) (*PublicTour, error) {
	return s.store.GetPublishedTourBySlug(ctx, slug)
}
func (s *TourUseCases) PublishOwnerTour(ctx context.Context, ownerID, tourID string) (*PublicTour, error) {
	return s.store.PublishOwnerTour(ctx, ownerID, tourID)
}
