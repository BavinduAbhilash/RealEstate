package api

import (
	"net/http"

	ownerhandlers "github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/routes"
	publichandlers "github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/handlers"
	publicroutes "github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/routes"
	listinglogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"
)

// API composes transport tasks. It has no database dependency: callers inject
// the logic persistence port, which the db package implements in production.
type API struct {
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(store listinglogic.Store) *API {
	service := listinglogic.NewService(store)
	return &API{
		owner:  ownerhandlers.New(service),
		public: publichandlers.New(service),
	}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
}
