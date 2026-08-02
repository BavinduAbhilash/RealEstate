package api

import (
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/handlers"
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/routes"
	logic "github.com/cryptogate/realestate/services/search-service/internal/logic/search"
	"net/http"
)

type API struct{ search *handlers.Handler }

func New(store logic.Store) *API                 { return &API{search: handlers.New(logic.NewService(store))} }
func (a *API) RegisterRoutes(mux *http.ServeMux) { routes.Register(mux, a.search) }
