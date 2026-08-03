package dto

import logic "github.com/cryptogate/realestate/services/media-service/internal/logic/media"

type CreateRequest struct {
	ID            string `json:"id"`
	PropertyID    string `json:"property_id"`
	MediaType     string `json:"media_type"`
	Purpose       string `json:"purpose"`
	StoragePath   string `json:"storage_path"`
	ContentType   string `json:"content_type"`
	SizeBytes     int64  `json:"size_bytes"`
	Checksum      string `json:"checksum"`
	Visibility    string `json:"visibility"`
	PublicURL     string `json:"public_url"`
	StorageBucket string `json:"storage_bucket"`
}

func (r CreateRequest) Input(ownerID string) logic.MediaAssetInput {
	return logic.MediaAssetInput{ID: r.ID, OwnerUserID: ownerID, PropertyID: r.PropertyID, MediaType: r.MediaType, Purpose: r.Purpose, StoragePath: r.StoragePath, ContentType: r.ContentType, SizeBytes: r.SizeBytes, Checksum: r.Checksum, Visibility: r.Visibility, PublicURL: r.PublicURL, StorageBucket: r.StorageBucket}
}
