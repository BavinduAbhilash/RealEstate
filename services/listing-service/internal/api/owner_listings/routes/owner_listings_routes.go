package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/services/listing-service/internal/api/owner_listings/handlers"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	registerAt(mux, "/v1/listings", handler)
	registerAt(mux, "/v1/owner/listings", handler)
}

func registerAt(mux *http.ServeMux, base string, handler *handlers.Handler) {
	mux.HandleFunc("POST "+base, handler.Create)
	mux.HandleFunc("GET "+base, handler.List)
	mux.HandleFunc("GET "+base+"/{id}", handler.Detail)
	mux.HandleFunc("PATCH "+base+"/{id}", handler.Update)
	mux.HandleFunc("DELETE "+base+"/{id}", handler.Delete)
	mux.HandleFunc("POST "+base+"/{id}/submit-review", handler.SubmitReview)
	mux.HandleFunc("POST "+base+"/{id}/publish", handler.Publish)
	mux.HandleFunc("POST "+base+"/{id}/unpublish", handler.Unpublish)
}
