package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/walking-point-service/internal/repository"
)

type WalkingRepository interface {
	ListOwnerTourGraph(ctx context.Context, ownerUserID string, tourID string) (*repository.TourGraph, error)
	CreateOwnerTourNode(ctx context.Context, input repository.CreateTourNodeInput) (*repository.TourNode, error)
	UpdateOwnerTourNode(ctx context.Context, input repository.UpdateTourNodeInput) (*repository.TourNode, error)
	DeleteOwnerTourNode(ctx context.Context, ownerUserID string, tourID string, nodeID string) error
	CreateOwnerTourEdge(ctx context.Context, input repository.CreateTourEdgeInput) (*repository.TourEdge, error)
	DeleteOwnerTourEdge(ctx context.Context, ownerUserID string, tourID string, edgeID string) error
}
