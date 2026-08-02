package leads

import "context"

type Store interface {
	CreateAnonymousLead(context.Context, AnonymousLeadInput) (*Lead, error)
	ListOwnerLeads(context.Context, string) ([]Lead, error)
	GetOwnerLead(context.Context, string, string) (*Lead, error)
	UpdateOwnerLeadStatus(context.Context, string, string, string) error
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) CreateAnonymousLead(ctx context.Context, input AnonymousLeadInput) (*Lead, error) {
	return s.store.CreateAnonymousLead(ctx, input)
}

func (s *Service) ListOwnerLeads(ctx context.Context, ownerID string) ([]Lead, error) {
	return s.store.ListOwnerLeads(ctx, ownerID)
}

func (s *Service) GetOwnerLead(ctx context.Context, ownerID, leadID string) (*Lead, error) {
	return s.store.GetOwnerLead(ctx, ownerID, leadID)
}

func (s *Service) UpdateOwnerLeadStatus(ctx context.Context, ownerID, leadID, status string) error {
	return s.store.UpdateOwnerLeadStatus(ctx, ownerID, leadID, status)
}
