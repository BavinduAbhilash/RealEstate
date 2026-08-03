package api

import (
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/handlers"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/routes"
	graphlogic "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/owner_tour_graph"
	domain "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"
	"net/http"
)

type API struct{ graph *handlers.Handler }

func New(graph *graphlogic.OwnerTourGraphLogic) *API { return &API{graph: handlers.New(graph)} }
func ComposeWalkingPointAPISlicesFromStore(store domain.Store) *API {
	return New(graphlogic.NewOwnerTourGraphLogic(store))
}
func (a *API) RegisterRoutes(mux *http.ServeMux) { routes.Register(mux, a.graph) }
