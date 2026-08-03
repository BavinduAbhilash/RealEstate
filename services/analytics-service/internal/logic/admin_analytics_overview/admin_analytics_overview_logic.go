package admin_analytics_overview

import domain "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"

// AdminAnalyticsOverviewLogic is the independently composable logic layer for the admin_analytics_overview API.
type AdminAnalyticsOverviewLogic struct {
	*domain.AnalyticsUseCases
}

func NewAdminAnalyticsOverviewLogic(store domain.Store) *AdminAnalyticsOverviewLogic {
	return &AdminAnalyticsOverviewLogic{AnalyticsUseCases: domain.NewAnalyticsUseCases(store)}
}
