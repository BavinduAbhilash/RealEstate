package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/lead-service/internal/repository"
)

type LeadRepository interface {
	CreateAnonymousLead(ctx context.Context, input repository.AnonymousLeadInput) (*repository.Lead, error)
	ListOwnerLeads(ctx context.Context, ownerUserID string) ([]repository.Lead, error)
	GetOwnerLead(ctx context.Context, ownerUserID string, leadID string) (*repository.Lead, error)
	UpdateOwnerLeadStatus(ctx context.Context, ownerUserID string, leadID string, status string) error
}
