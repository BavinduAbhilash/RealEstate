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
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) CreateTourJob(ctx context.Context, input CreateTourJobInput) (*TourJob, error) {
	return s.store.CreateTourJob(ctx, input)
}
func (s *Service) GetOwnerTourJob(ctx context.Context, ownerID, jobID string) (*TourJob, error) {
	return s.store.GetOwnerTourJob(ctx, ownerID, jobID)
}
func (s *Service) CancelOwnerTourJob(ctx context.Context, ownerID, jobID string) (*TourJob, error) {
	return s.store.CancelOwnerTourJob(ctx, ownerID, jobID)
}
func (s *Service) GetPublishedTourBySlug(ctx context.Context, slug string) (*PublicTour, error) {
	return s.store.GetPublishedTourBySlug(ctx, slug)
}
func (s *Service) PublishOwnerTour(ctx context.Context, ownerID, tourID string) (*PublicTour, error) {
	return s.store.PublishOwnerTour(ctx, ownerID, tourID)
}
