package public_leads

import domain "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"

// PublicLeadsLogic is the independently composable logic layer for the public_leads API.
type PublicLeadsLogic struct {
	*domain.LeadUseCases
}

func NewPublicLeadsLogic(store domain.Store) *PublicLeadsLogic {
	return &PublicLeadsLogic{LeadUseCases: domain.NewLeadUseCases(store)}
}
