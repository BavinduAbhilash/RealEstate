package public_events

import domain "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"

// PublicEventsLogic is the independently composable logic layer for the public_events API.
type PublicEventsLogic struct {
	*domain.AnalyticsUseCases
}

func NewPublicEventsLogic(store domain.Store) *PublicEventsLogic {
	return &PublicEventsLogic{AnalyticsUseCases: domain.NewAnalyticsUseCases(store)}
}
