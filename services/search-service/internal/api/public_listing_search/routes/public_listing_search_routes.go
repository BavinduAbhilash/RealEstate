package routes

import (
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/public/search/listings", handler.Search)
	mux.HandleFunc("GET /v1/public/listings", handler.Search)
}
