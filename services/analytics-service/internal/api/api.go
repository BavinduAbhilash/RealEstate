package api

import (
	adminhandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/admin_analytics_overview/handlers"
	adminroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/admin_analytics_overview/routes"
	ownerhandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/owner_listing_analytics/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/owner_listing_analytics/routes"
	publichandlers "github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/handlers"
	publicroutes "github.com/cryptogate/realestate/services/analytics-service/internal/api/public_events/routes"
	logic "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
	"net/http"
)

type API struct {
	admin  *adminhandlers.Handler
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(store logic.Store) *API {
	service := logic.NewService(store)
	return &API{admin: adminhandlers.New(service), owner: ownerhandlers.New(service), public: publichandlers.New(service)}
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
	adminroutes.Register(mux, a.admin)
}
