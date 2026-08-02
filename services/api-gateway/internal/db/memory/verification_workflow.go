package memory

import (
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) SubmitOwnerVerification(ownerID string, input VerificationInput) (*OwnerVerification, error) {
	if input.VerificationType == "" {
		return nil, errValidation
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	now := time.Now().UTC()
	verification := &OwnerVerification{
		ID:               uuid.NewString(),
		UserID:           ownerID,
		Status:           "pending",
		VerificationType: input.VerificationType,
		SubmittedAt:      &now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	s.OwnerVerifications[verification.ID] = verification
	s.publishEventLocked(events.VerificationSubmittedV1, map[string]any{"verification_id": verification.ID, "user_id": ownerID})
	return verification, nil
}

func (s *Store) SubmitPropertyDocument(ownerID string, propertyID string, input DocumentInput) (*PropertyDocument, error) {
	if input.DocumentType == "" {
		return nil, errValidation
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	listing := s.Listings[propertyID]
	if listing == nil {
		return nil, errNotFound
	}
	if listing.OwnerUserID != ownerID {
		return nil, errForbidden
	}
	mediaID := input.MediaAssetID
	if mediaID == "" {
		now := time.Now().UTC()
		asset := &MediaAsset{
			ID:            uuid.NewString(),
			OwnerUserID:   ownerID,
			PropertyID:    propertyID,
			MediaType:     "document",
			Purpose:       input.DocumentType,
			StorageBucket: "realestate-private",
			StoragePath:   "private/documents/" + ownerID + "/" + uuid.NewString(),
			ContentType:   defaultString(input.ContentType, "application/pdf"),
			SizeBytes:     input.SizeBytes,
			Status:        "uploaded",
			Visibility:    visibilityPrivate,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		s.MediaAssets[asset.ID] = asset
		mediaID = asset.ID
	}
	asset := s.MediaAssets[mediaID]
	if asset == nil || asset.OwnerUserID != ownerID || asset.PropertyID != propertyID {
		return nil, errValidation
	}
	now := time.Now().UTC()
	doc := &PropertyDocument{
		ID:           uuid.NewString(),
		PropertyID:   propertyID,
		OwnerUserID:  ownerID,
		DocumentType: input.DocumentType,
		MediaAssetID: mediaID,
		Status:       "pending",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.PropertyDocuments[doc.ID] = doc
	trust := s.ensureTrustLocked(propertyID)
	trust.DocumentsUploaded = true
	trust.Score = calculateTrustScore(trust)
	trust.UpdatedAt = now
	return doc, nil
}

func (s *Store) OwnerVerificationStatus(ownerID string) map[string]any {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	verifications := []OwnerVerification{}
	for _, verification := range s.OwnerVerifications {
		if verification.UserID == ownerID {
			verifications = append(verifications, *verification)
		}
	}
	return map[string]any{"verifications": verifications}
}

func (s *Store) AdminReviewVerification(adminID string, verificationID string, approved bool, reason string) (any, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	now := time.Now().UTC()
	if verification := s.OwnerVerifications[verificationID]; verification != nil {
		verification.ReviewedBy = adminID
		verification.ReviewedAt = &now
		verification.UpdatedAt = now
		if approved {
			verification.Status = "approved"
			for _, listing := range s.Listings {
				if listing.OwnerUserID == verification.UserID {
					trust := s.ensureTrustLocked(listing.ID)
					trust.OwnerIdentityVerified = true
					trust.Score = calculateTrustScore(trust)
					trust.UpdatedAt = now
				}
			}
			s.publishEventLocked(events.NotificationRequestedV1, map[string]any{"template_key": "verification.approved.v1", "user_id": verification.UserID})
			s.AddAuditLocked(adminID, "verification.approve", "owner_verification", verification.ID, nil)
		} else {
			verification.Status = "rejected"
			verification.RejectionReason = reason
			s.publishEventLocked(events.NotificationRequestedV1, map[string]any{"template_key": "verification.rejected.v1", "user_id": verification.UserID})
			s.AddAuditLocked(adminID, "verification.reject", "owner_verification", verification.ID, map[string]any{"reason": reason})
		}
		return verification, nil
	}
	if doc := s.PropertyDocuments[verificationID]; doc != nil {
		doc.ReviewedBy = adminID
		doc.ReviewedAt = &now
		doc.UpdatedAt = now
		if approved {
			doc.Status = "approved"
			trust := s.ensureTrustLocked(doc.PropertyID)
			trust.DocumentsUploaded = true
			if doc.DocumentType == "lawyer_review_document" {
				trust.LawyerReviewed = true
			}
			trust.Score = calculateTrustScore(trust)
			trust.UpdatedAt = now
			s.AddAuditLocked(adminID, "verification.approve", "property_document", doc.ID, nil)
		} else {
			doc.Status = "rejected"
			doc.RejectionReason = reason
			s.AddAuditLocked(adminID, "verification.reject", "property_document", doc.ID, map[string]any{"reason": reason})
		}
		return doc, nil
	}
	return nil, errNotFound
}
