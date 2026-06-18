package repository

import "time"

type TourForWalking struct {
	TourID             string
	PropertyID         string
	Slug               string
	PublicAssetBaseURL string
	TourJobID          string
}

type TourGraph struct {
	TourID string     `json:"tour_id"`
	Nodes  []TourNode `json:"nodes"`
	Edges  []TourEdge `json:"edges"`
}

type TourNode struct {
	ID           string    `json:"id"`
	TourID       string    `json:"tour_id"`
	RoomID       string    `json:"room_id,omitempty"`
	NodeKey      string    `json:"node_key"`
	PositionX    float64   `json:"position_x"`
	PositionY    float64   `json:"position_y"`
	PositionZ    float64   `json:"position_z"`
	RotationX    float64   `json:"rotation_x"`
	RotationY    float64   `json:"rotation_y"`
	RotationZ    float64   `json:"rotation_z"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type TourEdge struct {
	ID         string    `json:"id"`
	TourID     string    `json:"tour_id"`
	FromNodeID string    `json:"from_node_id"`
	ToNodeID   string    `json:"to_node_id"`
	EdgeType   string    `json:"edge_type"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateTourNodeInput struct {
	OwnerUserID  string
	TourID       string
	RoomID       string
	NodeKey      string
	PositionX    float64
	PositionY    float64
	PositionZ    float64
	RotationX    float64
	RotationY    float64
	RotationZ    float64
	ThumbnailURL string
	SortOrder    int
}

type UpdateTourNodeInput struct {
	OwnerUserID  string
	TourID       string
	NodeID       string
	RoomID       *string
	NodeKey      *string
	PositionX    *float64
	PositionY    *float64
	PositionZ    *float64
	RotationX    *float64
	RotationY    *float64
	RotationZ    *float64
	ThumbnailURL *string
	SortOrder    *int
}

type CreateTourEdgeInput struct {
	OwnerUserID string
	TourID      string
	FromNodeID  string
	ToNodeID    string
	EdgeType    string
}
