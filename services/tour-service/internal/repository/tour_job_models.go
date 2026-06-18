package repository

import "time"

type CreateTourJobInput struct {
	PropertyID        string
	OwnerUserID       string
	VideoMediaAssetID string
}

type TourJob struct {
	ID                string
	PropertyID        string
	VideoMediaAssetID string
	Status            string
	QualityScore      float64
	FailureReason     string
	PaymentOrderID    string
	CreatedBy         string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	StartedAt         *time.Time
	CompletedAt       *time.Time
}

type QualityCheckTarget struct {
	TourJobID         string
	PropertyID        string
	VideoMediaAssetID string
	CreatedBy         string
	Status            string
	ContentType       string
	SizeBytes         int64
}

type PublicTour struct {
	ID                  string       `json:"id"`
	PropertyID          string       `json:"property_id"`
	Slug                string       `json:"slug"`
	Status              string       `json:"status"`
	ManifestStoragePath string       `json:"manifest_storage_path,omitempty"`
	PublicAssetBaseURL  string       `json:"public_asset_base_url,omitempty"`
	Manifest            TourManifest `json:"manifest"`
}

type TourManifest struct {
	TourID      string            `json:"tour_id"`
	PropertyID  string            `json:"property_id"`
	Version     int               `json:"version"`
	Asset       ManifestAsset     `json:"asset"`
	StartNodeID string            `json:"start_node_id"`
	Rooms       []ManifestRoom    `json:"rooms"`
	Nodes       []ManifestNode    `json:"nodes"`
	Hotspots    []ManifestHotspot `json:"hotspots"`
}

type ManifestAsset struct {
	Type   string `json:"type"`
	Format string `json:"format"`
	URL    string `json:"url"`
}

type ManifestRoom struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	NodeIDs []string `json:"node_ids"`
}

type ManifestNode struct {
	ID           string    `json:"id"`
	RoomID       string    `json:"room_id"`
	Position     []float64 `json:"position"`
	Rotation     []float64 `json:"rotation"`
	Next         []string  `json:"next"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
}

type ManifestHotspot struct {
	ID          string    `json:"id"`
	NodeID      string    `json:"node_id"`
	Label       string    `json:"label"`
	Description string    `json:"description,omitempty"`
	Type        string    `json:"type"`
	Position    []float64 `json:"position"`
}
