package owner_leads

import domain "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"

// OwnerLeadsLogic is the independently composable logic layer for the owner_leads API.
type OwnerLeadsLogic struct {
	*domain.LeadUseCases
}

func NewOwnerLeadsLogic(store domain.Store) *OwnerLeadsLogic {
	return &OwnerLeadsLogic{LeadUseCases: domain.NewLeadUseCases(store)}
}
