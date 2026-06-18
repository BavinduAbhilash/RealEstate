package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/repository"
)

type createTourNodeRequest struct {
	RoomID       string    `json:"room_id"`
	NodeKey      string    `json:"node_key"`
	Position     []float64 `json:"position"`
	Rotation     []float64 `json:"rotation"`
	PositionX    float64   `json:"position_x"`
	PositionY    float64   `json:"position_y"`
	PositionZ    float64   `json:"position_z"`
	RotationX    float64   `json:"rotation_x"`
	RotationY    float64   `json:"rotation_y"`
	RotationZ    float64   `json:"rotation_z"`
	ThumbnailURL string    `json:"thumbnail_url"`
	SortOrder    int       `json:"sort_order"`
}

type updateTourNodeRequest struct {
	RoomID       *string   `json:"room_id"`
	NodeKey      *string   `json:"node_key"`
	Position     []float64 `json:"position"`
	Rotation     []float64 `json:"rotation"`
	PositionX    *float64  `json:"position_x"`
	PositionY    *float64  `json:"position_y"`
	PositionZ    *float64  `json:"position_z"`
	RotationX    *float64  `json:"rotation_x"`
	RotationY    *float64  `json:"rotation_y"`
	RotationZ    *float64  `json:"rotation_z"`
	ThumbnailURL *string   `json:"thumbnail_url"`
	SortOrder    *int      `json:"sort_order"`
}

func (api *API) handleOwnerListTourGraph(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	graph, err := api.repo.ListOwnerTourGraph(r.Context(), ownerUserID, r.PathValue("id"))
	if err != nil {
		writeRepositoryError(w, r, err, "could not load tour graph")
		return
	}
	response.Write(w, r, http.StatusOK, graph)
}

func (api *API) handleOwnerCreateTourNode(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	var request createTourNodeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	applyCreateVectors(&request)
	node, err := api.repo.CreateOwnerTourNode(r.Context(), repository.CreateTourNodeInput{
		OwnerUserID:  ownerUserID,
		TourID:       r.PathValue("id"),
		RoomID:       request.RoomID,
		NodeKey:      request.NodeKey,
		PositionX:    request.PositionX,
		PositionY:    request.PositionY,
		PositionZ:    request.PositionZ,
		RotationX:    request.RotationX,
		RotationY:    request.RotationY,
		RotationZ:    request.RotationZ,
		ThumbnailURL: request.ThumbnailURL,
		SortOrder:    request.SortOrder,
	})
	if err != nil {
		writeRepositoryError(w, r, err, "could not create tour node")
		return
	}
	response.Write(w, r, http.StatusCreated, node)
}

func (api *API) handleOwnerUpdateTourNode(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	var request updateTourNodeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	applyUpdateVectors(&request)
	node, err := api.repo.UpdateOwnerTourNode(r.Context(), repository.UpdateTourNodeInput{
		OwnerUserID:  ownerUserID,
		TourID:       r.PathValue("id"),
		NodeID:       r.PathValue("nodeId"),
		RoomID:       request.RoomID,
		NodeKey:      request.NodeKey,
		PositionX:    request.PositionX,
		PositionY:    request.PositionY,
		PositionZ:    request.PositionZ,
		RotationX:    request.RotationX,
		RotationY:    request.RotationY,
		RotationZ:    request.RotationZ,
		ThumbnailURL: request.ThumbnailURL,
		SortOrder:    request.SortOrder,
	})
	if err != nil {
		writeRepositoryError(w, r, err, "could not update tour node")
		return
	}
	response.Write(w, r, http.StatusOK, node)
}

func (api *API) handleOwnerDeleteTourNode(w http.ResponseWriter, r *http.Request) {
	ownerUserID := userIDFromHeader(r)
	if ownerUserID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "owner user id is required")
		return
	}
	if err := api.repo.DeleteOwnerTourNode(r.Context(), ownerUserID, r.PathValue("id"), r.PathValue("nodeId")); err != nil {
		writeRepositoryError(w, r, err, "could not delete tour node")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"deleted": true})
}

func applyCreateVectors(request *createTourNodeRequest) {
	if len(request.Position) >= 3 {
		request.PositionX = request.Position[0]
		request.PositionY = request.Position[1]
		request.PositionZ = request.Position[2]
	}
	if len(request.Rotation) >= 3 {
		request.RotationX = request.Rotation[0]
		request.RotationY = request.Rotation[1]
		request.RotationZ = request.Rotation[2]
	}
}

func applyUpdateVectors(request *updateTourNodeRequest) {
	if len(request.Position) >= 3 {
		request.PositionX = floatPtr(request.Position[0])
		request.PositionY = floatPtr(request.Position[1])
		request.PositionZ = floatPtr(request.Position[2])
	}
	if len(request.Rotation) >= 3 {
		request.RotationX = floatPtr(request.Rotation[0])
		request.RotationY = floatPtr(request.Rotation[1])
		request.RotationZ = floatPtr(request.Rotation[2])
	}
}

func floatPtr(value float64) *float64 {
	return &value
}
