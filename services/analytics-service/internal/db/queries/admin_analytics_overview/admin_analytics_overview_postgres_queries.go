package admin_analytics_overview

import storage "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/analytics"

// AdminAnalyticsOverviewQueries is the database layer owned by the admin_analytics_overview API slice.
type AdminAnalyticsOverviewQueries struct {
	*storage.PostgresAnalyticsRepository
}

func NewAdminAnalyticsOverviewQueries(repository *storage.PostgresAnalyticsRepository) *AdminAnalyticsOverviewQueries {
	return &AdminAnalyticsOverviewQueries{PostgresAnalyticsRepository: repository}
}
