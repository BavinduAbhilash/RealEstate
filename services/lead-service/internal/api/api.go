package api

import (
	"net/http"

	ownerhandlers "github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/handlers"
	ownerroutes "github.com/cryptogate/realestate/services/lead-service/internal/api/owner_leads/routes"
	publichandlers "github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/handlers"
	publicroutes "github.com/cryptogate/realestate/services/lead-service/internal/api/public_leads/routes"
	leadlogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"
)

type API struct {
	owner  *ownerhandlers.Handler
	public *publichandlers.Handler
}

func New(store leadlogic.Store) *API {
	service := leadlogic.NewService(store)
	return &API{owner: ownerhandlers.New(service), public: publichandlers.New(service)}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	publicroutes.Register(mux, a.public)
	ownerroutes.Register(mux, a.owner)
}
