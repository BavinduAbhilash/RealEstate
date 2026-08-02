package dto

import logic "github.com/cryptogate/realestate/services/media-service/internal/logic/media"

type CreateRequest struct {
	PropertyID string `json:"property_id"`
	MediaType  string `json:"media_type"`
	Purpose    string `json:"purpose"`
}

func (r CreateRequest) Input(userID string) logic.UploadSessionInput {
	return logic.UploadSessionInput{UserID: userID, PropertyID: r.PropertyID, MediaType: r.MediaType, Purpose: r.Purpose}
}
