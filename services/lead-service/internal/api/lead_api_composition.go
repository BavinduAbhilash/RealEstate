package api

import (
	"net/http"

	ownerhandlers "github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/routes"
	publichandlers "github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/handlers"
	publicroutes "github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/routes"
	domain "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"
	ownerlogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/owner_leads"
	publiclogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/public_leads"
)

type API struct {
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(owner *ownerlogic.OwnerLeadsLogic, public *publiclogic.PublicLeadsLogic) *API {
	return &API{owner: ownerhandlers.New(owner), public: publichandlers.New(public)}
}
func ComposeLeadAPISlicesFromStore(store domain.Store) *API {
	return New(ownerlogic.NewOwnerLeadsLogic(store), publiclogic.NewPublicLeadsLogic(store))
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
}
