package owner_listing_analytics

import domain "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"

// OwnerListingAnalyticsLogic is the independently composable logic layer for the owner_listing_analytics API.
type OwnerListingAnalyticsLogic struct {
	*domain.AnalyticsUseCases
}

func NewOwnerListingAnalyticsLogic(store domain.Store) *OwnerListingAnalyticsLogic {
	return &OwnerListingAnalyticsLogic{AnalyticsUseCases: domain.NewAnalyticsUseCases(store)}
}
