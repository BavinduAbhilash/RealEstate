package owner_listing_analytics

import storage "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/analytics"

// OwnerListingAnalyticsQueries is the database layer owned by the owner_listing_analytics API slice.
type OwnerListingAnalyticsQueries struct {
	*storage.PostgresAnalyticsRepository
}

func NewOwnerListingAnalyticsQueries(repository *storage.PostgresAnalyticsRepository) *OwnerListingAnalyticsQueries {
	return &OwnerListingAnalyticsQueries{PostgresAnalyticsRepository: repository}
}
