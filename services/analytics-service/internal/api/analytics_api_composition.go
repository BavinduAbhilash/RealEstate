package api

import (
	adminhandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/admin_analytics_overview/handlers"
	adminroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/admin_analytics_overview/routes"
	ownerhandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/owner_listing_analytics/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/owner_listing_analytics/routes"
	publichandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/handlers"
	publicroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/routes"
	adminlogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/admin_analytics_overview"
	domain "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
	ownerlogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/owner_listing_analytics"
	publiclogic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/public_events"
	"net/http"
)

type API struct {
	admin  *adminhandlers.Handler
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(admin *adminlogic.AdminAnalyticsOverviewLogic, owner *ownerlogic.OwnerListingAnalyticsLogic, public *publiclogic.PublicEventsLogic) *API {
	return &API{admin: adminhandlers.New(admin), owner: ownerhandlers.New(owner), public: publichandlers.New(public)}
}
func ComposeAnalyticsAPISlicesFromStore(store domain.Store) *API {
	return New(adminlogic.NewAdminAnalyticsOverviewLogic(store), ownerlogic.NewOwnerListingAnalyticsLogic(store), publiclogic.NewPublicEventsLogic(store))
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
	adminroutes.Register(mux, a.admin)
}
