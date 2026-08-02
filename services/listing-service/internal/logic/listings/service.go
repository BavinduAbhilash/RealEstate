package listings

import "context"

// Store is the persistence port for listing use cases. API packages depend on
// Service, while PostgreSQL implements this port under internal/db.
type Store interface {
	CreateProperty(context.Context, CreatePropertyInput) (*Property, error)
	SearchPublished(context.Context, SearchFilters) ([]PublicListing, error)
	GetPublicBySlug(context.Context, string) (*PublicListing, error)
	ListOwnerProperties(context.Context, string) ([]Property, error)
	GetOwnerProperty(context.Context, string, string) (*Property, error)
	UpdateOwnerProperty(context.Context, string, string, UpdatePropertyInput) (*Property, error)
	DeleteDraftProperty(context.Context, string, string) error
	UpdateOwnerStatus(context.Context, string, string, string) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreateProperty(ctx context.Context, input CreatePropertyInput) (*Property, error) {
	return s.store.CreateProperty(ctx, input)
}

func (s *Service) SearchPublished(ctx context.Context, filters SearchFilters) ([]PublicListing, error) {
	return s.store.SearchPublished(ctx, filters)
}

func (s *Service) GetPublicBySlug(ctx context.Context, slug string) (*PublicListing, error) {
	return s.store.GetPublicBySlug(ctx, slug)
}

func (s *Service) ListOwnerProperties(ctx context.Context, ownerID string) ([]Property, error) {
	return s.store.ListOwnerProperties(ctx, ownerID)
}

func (s *Service) GetOwnerProperty(ctx context.Context, ownerID, propertyID string) (*Property, error) {
	return s.store.GetOwnerProperty(ctx, ownerID, propertyID)
}

func (s *Service) UpdateOwnerProperty(ctx context.Context, ownerID, propertyID string, input UpdatePropertyInput) (*Property, error) {
	return s.store.UpdateOwnerProperty(ctx, ownerID, propertyID, input)
}

func (s *Service) DeleteDraftProperty(ctx context.Context, ownerID, propertyID string) error {
	return s.store.DeleteDraftProperty(ctx, ownerID, propertyID)
}

func (s *Service) SubmitForReview(ctx context.Context, ownerID, propertyID string) error {
	return s.store.UpdateOwnerStatus(ctx, ownerID, propertyID, "pending_review")
}

func (s *Service) Publish(ctx context.Context, ownerID, propertyID string) error {
	return s.store.UpdateOwnerStatus(ctx, ownerID, propertyID, "published")
}

func (s *Service) Unpublish(ctx context.Context, ownerID, propertyID string) error {
	return s.store.UpdateOwnerStatus(ctx, ownerID, propertyID, "unpublished")
}
