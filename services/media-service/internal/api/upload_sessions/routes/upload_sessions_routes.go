package routes

import (
	"github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, handler *handlers.Handler) {
	for _, base := range []string{"/v1/media", "/v1/owner/media"} {
		mux.HandleFunc("POST "+base+"/upload-session", handler.Create)
		mux.HandleFunc("POST "+base+"/upload-sessions", handler.Create)
	}
}
