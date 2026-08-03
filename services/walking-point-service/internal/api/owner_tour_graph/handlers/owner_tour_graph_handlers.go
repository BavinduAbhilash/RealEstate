package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/owner_tour_graph/dto"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/owner_tour_graph"
	"net/http"
)

type Handler struct {
	graph *tasklogic.OwnerTourGraphLogic
}

func New(service *tasklogic.OwnerTourGraphLogic) *Handler { return &Handler{graph: service} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	graph, err := h.graph.ListOwnerTourGraph(r.Context(), ownerID, r.PathValue("id"))
	if err != nil {
		shared.WriteStoreError(w, r, err, "could not load tour graph")
		return
	}
	response.Write(w, r, http.StatusOK, graph)
}
func (h *Handler) CreateNode(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.CreateNodeRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	node, err := h.graph.CreateOwnerTourNode(r.Context(), request.Input(ownerID, r.PathValue("id")))
	if err != nil {
		shared.WriteStoreError(w, r, err, "could not create tour node")
		return
	}
	response.Write(w, r, http.StatusCreated, node)
}
func (h *Handler) UpdateNode(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.UpdateNodeRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	node, err := h.graph.UpdateOwnerTourNode(r.Context(), request.Input(ownerID, r.PathValue("id"), r.PathValue("nodeId")))
	if err != nil {
		shared.WriteStoreError(w, r, err, "could not update tour node")
		return
	}
	response.Write(w, r, http.StatusOK, node)
}
func (h *Handler) DeleteNode(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	if err := h.graph.DeleteOwnerTourNode(r.Context(), ownerID, r.PathValue("id"), r.PathValue("nodeId")); err != nil {
		shared.WriteStoreError(w, r, err, "could not delete tour node")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"deleted": true})
}
func (h *Handler) CreateEdge(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	var request dto.CreateEdgeRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	edge, err := h.graph.CreateOwnerTourEdge(r.Context(), request.Input(ownerID, r.PathValue("id")))
	if err != nil {
		shared.WriteStoreError(w, r, err, "could not create tour edge")
		return
	}
	response.Write(w, r, http.StatusCreated, edge)
}
func (h *Handler) DeleteEdge(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := requireOwner(w, r)
	if !ok {
		return
	}
	if err := h.graph.DeleteOwnerTourEdge(r.Context(), ownerID, r.PathValue("id"), r.PathValue("edgeId")); err != nil {
		shared.WriteStoreError(w, r, err, "could not delete tour edge")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"deleted": true})
}
func requireOwner(w http.ResponseWriter, r *http.Request) (string, bool) {
	ownerID := shared.UserID(r)
	if ownerID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return "", false
	}
	return ownerID, true
}
