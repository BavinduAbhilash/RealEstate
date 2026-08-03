package public_events

import storage "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/analytics"

// PublicEventsQueries is the database layer owned by the public_events API slice.
type PublicEventsQueries struct {
	*storage.PostgresAnalyticsRepository
}

func NewPublicEventsQueries(repository *storage.PostgresAnalyticsRepository) *PublicEventsQueries {
	return &PublicEventsQueries{PostgresAnalyticsRepository: repository}
}
