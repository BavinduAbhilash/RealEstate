package routes

import (
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/handlers"
	"net/http"
)

func Register(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("GET /v1/owner/tours/{id}/nodes", h.List)
	mux.HandleFunc("POST /v1/owner/tours/{id}/nodes", h.CreateNode)
	mux.HandleFunc("PATCH /v1/owner/tours/{id}/nodes/{nodeId}", h.UpdateNode)
	mux.HandleFunc("DELETE /v1/owner/tours/{id}/nodes/{nodeId}", h.DeleteNode)
	mux.HandleFunc("POST /v1/owner/tours/{id}/edges", h.CreateEdge)
	mux.HandleFunc("DELETE /v1/owner/tours/{id}/edges/{edgeId}", h.DeleteEdge)
}
