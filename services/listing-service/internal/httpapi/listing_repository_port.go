package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/listing-service/internal/repository"
)

type ListingRepository interface {
	CreateProperty(ctx context.Context, input repository.CreatePropertyInput) (*repository.Property, error)
	SearchPublished(ctx context.Context, filters repository.SearchFilters) ([]repository.PublicListing, error)
	GetPublicBySlug(ctx context.Context, slug string) (*repository.PublicListing, error)
	ListOwnerProperties(ctx context.Context, ownerUserID string) ([]repository.Property, error)
	GetOwnerProperty(ctx context.Context, ownerUserID string, propertyID string) (*repository.Property, error)
	UpdateOwnerProperty(ctx context.Context, ownerUserID string, propertyID string, input repository.UpdatePropertyInput) (*repository.Property, error)
	DeleteDraftProperty(ctx context.Context, ownerUserID string, propertyID string) error
	UpdateOwnerStatus(ctx context.Context, ownerUserID string, propertyID string, status string) error
}
