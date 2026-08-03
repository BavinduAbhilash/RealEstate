package composition

import (
	api "github.com/cryptogate/realestate/services/analytics-service/internal/api"
	adminanalyticsoverviewdb "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/admin_analytics_overview"
	storage "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/analytics"
	ownerlistinganalyticsdb "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/owner_listing_analytics"
	publiceventsdb "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/public_events"
	adminanalyticsoverviewlogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/admin_analytics_overview"
	ownerlistinganalyticslogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/owner_listing_analytics"
	publiceventslogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/public_events"
)

// ComposeAnalyticsAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeAnalyticsAPISlices(repository *storage.PostgresAnalyticsRepository) *api.API {
	adminAnalyticsOverviewQueries := adminanalyticsoverviewdb.NewAdminAnalyticsOverviewQueries(repository)
	adminAnalyticsOverviewLogic := adminanalyticsoverviewlogic.NewAdminAnalyticsOverviewLogic(adminAnalyticsOverviewQueries)
	ownerListingAnalyticsQueries := ownerlistinganalyticsdb.NewOwnerListingAnalyticsQueries(repository)
	ownerListingAnalyticsLogic := ownerlistinganalyticslogic.NewOwnerListingAnalyticsLogic(ownerListingAnalyticsQueries)
	publicEventsQueries := publiceventsdb.NewPublicEventsQueries(repository)
	publicEventsLogic := publiceventslogic.NewPublicEventsLogic(publicEventsQueries)
	return api.New(adminAnalyticsOverviewLogic, ownerListingAnalyticsLogic, publicEventsLogic)
}
