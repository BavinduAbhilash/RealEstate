package dto

import logic "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"

type IdentityRequest struct {
	VerificationType string `json:"verification_type"`
}

func (r IdentityRequest) Input(id string) logic.IdentityVerificationInput {
	return logic.IdentityVerificationInput{UserID: id, VerificationType: r.VerificationType}
}

type PropertyDocumentRequest struct {
	DocumentType string `json:"document_type"`
	MediaAssetID string `json:"media_asset_id"`
}

func (r PropertyDocumentRequest) Input(ownerID, propertyID string) logic.PropertyDocumentInput {
	return logic.PropertyDocumentInput{OwnerUserID: ownerID, PropertyID: propertyID, DocumentType: r.DocumentType, MediaAssetID: r.MediaAssetID}
}
