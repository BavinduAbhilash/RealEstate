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
type TourGraphUseCases struct{ store Store }

func NewTourGraphUseCases(store Store) *TourGraphUseCases { return &TourGraphUseCases{store: store} }
func (s *TourGraphUseCases) ListOwnerTourGraph(ctx context.Context, ownerID, tourID string) (*TourGraph, error) {
	return s.store.ListOwnerTourGraph(ctx, ownerID, tourID)
}
func (s *TourGraphUseCases) CreateOwnerTourNode(ctx context.Context, input CreateTourNodeInput) (*TourNode, error) {
	return s.store.CreateOwnerTourNode(ctx, input)
}
func (s *TourGraphUseCases) UpdateOwnerTourNode(ctx context.Context, input UpdateTourNodeInput) (*TourNode, error) {
	return s.store.UpdateOwnerTourNode(ctx, input)
}
func (s *TourGraphUseCases) DeleteOwnerTourNode(ctx context.Context, ownerID, tourID, nodeID string) error {
	return s.store.DeleteOwnerTourNode(ctx, ownerID, tourID, nodeID)
}
func (s *TourGraphUseCases) CreateOwnerTourEdge(ctx context.Context, input CreateTourEdgeInput) (*TourEdge, error) {
	return s.store.CreateOwnerTourEdge(ctx, input)
}
func (s *TourGraphUseCases) DeleteOwnerTourEdge(ctx context.Context, ownerID, tourID, edgeID string) error {
	return s.store.DeleteOwnerTourEdge(ctx, ownerID, tourID, edgeID)
}
