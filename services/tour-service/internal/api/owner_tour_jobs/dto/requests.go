package dto

import logic "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"

type CreateRequest struct {
	VideoMediaAssetID string `json:"video_media_asset_id"`
}

func (r CreateRequest) Input(ownerID, propertyID string) logic.CreateTourJobInput {
	return logic.CreateTourJobInput{PropertyID: propertyID, OwnerUserID: ownerID, VideoMediaAssetID: r.VideoMediaAssetID}
}
