package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/handlers"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("GET /v1/public/listings", handler.Search)
	mux.HandleFunc("GET /v1/public/search/listings", handler.Search)
	mux.HandleFunc("GET /v1/public/listings/{slug}", handler.Detail)
}
