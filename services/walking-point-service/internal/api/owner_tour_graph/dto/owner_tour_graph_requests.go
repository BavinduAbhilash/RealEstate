package dto

import logic "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"

type CreateNodeRequest struct {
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

func (r CreateNodeRequest) Input(ownerID, tourID string) logic.CreateTourNodeInput {
	if len(r.Position) >= 3 {
		r.PositionX, r.PositionY, r.PositionZ = r.Position[0], r.Position[1], r.Position[2]
	}
	if len(r.Rotation) >= 3 {
		r.RotationX, r.RotationY, r.RotationZ = r.Rotation[0], r.Rotation[1], r.Rotation[2]
	}
	return logic.CreateTourNodeInput{OwnerUserID: ownerID, TourID: tourID, RoomID: r.RoomID, NodeKey: r.NodeKey, PositionX: r.PositionX, PositionY: r.PositionY, PositionZ: r.PositionZ, RotationX: r.RotationX, RotationY: r.RotationY, RotationZ: r.RotationZ, ThumbnailURL: r.ThumbnailURL, SortOrder: r.SortOrder}
}

type UpdateNodeRequest struct {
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

func (r UpdateNodeRequest) Input(ownerID, tourID, nodeID string) logic.UpdateTourNodeInput {
	if len(r.Position) >= 3 {
		r.PositionX, r.PositionY, r.PositionZ = floatPtr(r.Position[0]), floatPtr(r.Position[1]), floatPtr(r.Position[2])
	}
	if len(r.Rotation) >= 3 {
		r.RotationX, r.RotationY, r.RotationZ = floatPtr(r.Rotation[0]), floatPtr(r.Rotation[1]), floatPtr(r.Rotation[2])
	}
	return logic.UpdateTourNodeInput{OwnerUserID: ownerID, TourID: tourID, NodeID: nodeID, RoomID: r.RoomID, NodeKey: r.NodeKey, PositionX: r.PositionX, PositionY: r.PositionY, PositionZ: r.PositionZ, RotationX: r.RotationX, RotationY: r.RotationY, RotationZ: r.RotationZ, ThumbnailURL: r.ThumbnailURL, SortOrder: r.SortOrder}
}

type CreateEdgeRequest struct {
	FromNodeID string `json:"from_node_id"`
	ToNodeID   string `json:"to_node_id"`
	EdgeType   string `json:"edge_type"`
}

func (r CreateEdgeRequest) Input(ownerID, tourID string) logic.CreateTourEdgeInput {
	return logic.CreateTourEdgeInput{OwnerUserID: ownerID, TourID: tourID, FromNodeID: r.FromNodeID, ToNodeID: r.ToNodeID, EdgeType: r.EdgeType}
}
func floatPtr(value float64) *float64 { return &value }
