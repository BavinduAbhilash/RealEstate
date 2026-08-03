package routes

import (
	"github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	for _, base := range []string{"/v1/media", "/v1/owner/media"} {
		mux.HandleFunc("POST "+base+"/assets", handler.Create)
		mux.HandleFunc("POST "+base+"/complete-upload", handler.Create)
		mux.HandleFunc("GET "+base+"/{id}", handler.Detail)
		mux.HandleFunc("DELETE "+base+"/{id}", handler.Delete)
	}
	mux.HandleFunc("GET /v1/owner/media/assets/{id}", handler.Detail)
}
