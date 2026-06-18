package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/repository"
)

type createTourEdgeRequest struct {
	FromNodeID string `json:"from_node_id"`
	ToNodeID   string `json:"to_node_id"`
	EdgeType   string `json:"edge_type"`
}

func (api *API) handleOwnerCreateTourEdge(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	var request createTourEdgeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	edge, err := api.repo.CreateOwnerTourEdge(r.Context(), repository.CreateTourEdgeInput{
		OwnerUserID: ownerUserID,
		TourID:      r.PathValue("id"),
		FromNodeID:  request.FromNodeID,
		ToNodeID:    request.ToNodeID,
		EdgeType:    request.EdgeType,
	})
	if err != nil {
		writeRepositoryError(w, r, err, "could not create tour edge")
		return
	}
	response.Write(w, r, http.StatusCreated, edge)
}

func (api *API) handleOwnerDeleteTourEdge(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	if err := api.repo.DeleteOwnerTourEdge(r.Context(), ownerUserID, r.PathValue("id"), r.PathValue("edgeId")); err != nil {
		writeRepositoryError(w, r, err, "could not delete tour edge")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"deleted": true})
}
