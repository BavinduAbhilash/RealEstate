package owner_verification_leads_analytics

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// OwnerVerificationLeadsAnalyticsQueries is the data layer owned by the owner_verification_leads_analytics API slice.
type OwnerVerificationLeadsAnalyticsQueries struct {
	*memory.Store
}

func NewOwnerVerificationLeadsAnalyticsQueries(store *memory.Store) *OwnerVerificationLeadsAnalyticsQueries {
	return &OwnerVerificationLeadsAnalyticsQueries{Store: store}
}
