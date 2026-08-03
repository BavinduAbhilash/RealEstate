package routes

import (
	"github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	for _, prefix := range []string{"/v1", "/v1/owner"} {
		m.HandleFunc("POST "+prefix+"/verification/identity", h.SubmitIdentity)
		m.HandleFunc("GET "+prefix+"/verification/status", h.Status)
		m.HandleFunc("POST "+prefix+"/listings/{id}/documents", h.SubmitDocument)
		m.HandleFunc("GET "+prefix+"/listings/{id}/documents", h.Documents)
	}
}
