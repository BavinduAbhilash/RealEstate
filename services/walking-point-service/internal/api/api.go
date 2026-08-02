package api

import (
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/handlers"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/routes"
	logic "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"
	"net/http"
)

type API struct{ graph *handlers.Handler }

func New(store logic.Store) *API                 { return &API{graph: handlers.New(logic.NewService(store))} }
func (a *API) RegisterRoutes(mux *http.ServeMux) { routes.Register(mux, a.graph) }
