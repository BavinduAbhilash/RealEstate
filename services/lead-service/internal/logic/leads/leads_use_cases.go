package leads

import "context"

type Store interface {
	CreateAnonymousLead(context.Context, AnonymousLeadInput) (*Lead, error)
	ListOwnerLeads(context.Context, string) ([]Lead, error)
	GetOwnerLead(context.Context, string, string) (*Lead, error)
	UpdateOwnerLeadStatus(context.Context, string, string, string) error
}

type LeadUseCases struct{ store Store }

func NewLeadUseCases(store Store) *LeadUseCases { return &LeadUseCases{store: store} }

func (s *LeadUseCases) CreateAnonymousLead(ctx context.Context, input AnonymousLeadInput) (*Lead, error) {
	return s.store.CreateAnonymousLead(ctx, input)
}

func (s *LeadUseCases) ListOwnerLeads(ctx context.Context, ownerID string) ([]Lead, error) {
	return s.store.ListOwnerLeads(ctx, ownerID)
}

func (s *LeadUseCases) GetOwnerLead(ctx context.Context, ownerID, leadID string) (*Lead, error) {
	return s.store.GetOwnerLead(ctx, ownerID, leadID)
}

func (s *LeadUseCases) UpdateOwnerLeadStatus(ctx context.Context, ownerID, leadID, status string) error {
	return s.store.UpdateOwnerLeadStatus(ctx, ownerID, leadID, status)
}
