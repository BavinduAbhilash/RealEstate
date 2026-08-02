package tourgraph

import (
	"context"
	"database/sql"
	"errors"
)

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

type Store interface {
	ListOwnerTourGraph(context.Context, string, string) (*TourGraph, error)
	CreateOwnerTourNode(context.Context, CreateTourNodeInput) (*TourNode, error)
	UpdateOwnerTourNode(context.Context, UpdateTourNodeInput) (*TourNode, error)
	DeleteOwnerTourNode(context.Context, string, string, string) error
	CreateOwnerTourEdge(context.Context, CreateTourEdgeInput) (*TourEdge, error)
	DeleteOwnerTourEdge(context.Context, string, string, string) error
}
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) ListOwnerTourGraph(ctx context.Context, ownerID, tourID string) (*TourGraph, error) {
	return s.store.ListOwnerTourGraph(ctx, ownerID, tourID)
}
func (s *Service) CreateOwnerTourNode(ctx context.Context, input CreateTourNodeInput) (*TourNode, error) {
	return s.store.CreateOwnerTourNode(ctx, input)
}
func (s *Service) UpdateOwnerTourNode(ctx context.Context, input UpdateTourNodeInput) (*TourNode, error) {
	return s.store.UpdateOwnerTourNode(ctx, input)
}
func (s *Service) DeleteOwnerTourNode(ctx context.Context, ownerID, tourID, nodeID string) error {
	return s.store.DeleteOwnerTourNode(ctx, ownerID, tourID, nodeID)
}
func (s *Service) CreateOwnerTourEdge(ctx context.Context, input CreateTourEdgeInput) (*TourEdge, error) {
	return s.store.CreateOwnerTourEdge(ctx, input)
}
func (s *Service) DeleteOwnerTourEdge(ctx context.Context, ownerID, tourID, edgeID string) error {
	return s.store.DeleteOwnerTourEdge(ctx, ownerID, tourID, edgeID)
}
