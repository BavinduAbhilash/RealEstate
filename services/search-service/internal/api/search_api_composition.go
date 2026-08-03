package api

import (
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/handlers"
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/routes"
	searchlogic "github.com/cryptogate/realestate/services/search-service/internal/logic/public_listing_search"
	domain "github.com/cryptogate/realestate/services/search-service/internal/logic/search"
	"net/http"
)

type API struct{ search *handlers.Handler }

func New(search *searchlogic.PublicListingSearchLogic) *API {
	return &API{search: handlers.New(search)}
}
func ComposeSearchAPISlicesFromStore(store domain.Store) *API {
	return New(searchlogic.NewPublicListingSearchLogic(store))
}
func (a *API) RegisterRoutes(mux *http.ServeMux) { routes.Register(mux, a.search) }
