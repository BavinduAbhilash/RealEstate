package api

import (
	"net/http"

	ownerhandlers "github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/routes"
	publichandlers "github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/handlers"
	publicroutes "github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/routes"
	domain "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"
	ownerlogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/owner_listings"
	publiclogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/public_listings"
)

// API composes transport tasks. It has no database dependency: callers inject
// the logic persistence port, which the db package implements in production.
type API struct {
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(owner *ownerlogic.OwnerListingsLogic, public *publiclogic.PublicListingsLogic) *API {
	return &API{
		owner:  ownerhandlers.New(owner),
		public: publichandlers.New(public),
	}
}
func ComposeListingAPISlicesFromStore(store domain.Store) *API {
	return New(ownerlogic.NewOwnerListingsLogic(store), publiclogic.NewPublicListingsLogic(store))
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
}
