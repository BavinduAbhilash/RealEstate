package memory

import (
	"fmt"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) CreateMedia(ownerID string, input MediaInput) (*MediaAsset, error) {
	if input.PropertyID != "" {
		listing := s.Listings[input.PropertyID]
		if listing == nil {
			return nil, errNotFound
		}
		if listing.OwnerUserID != ownerID {
			return nil, errForbidden
		}
	}
	if input.MediaType == "" || input.Purpose == "" {
		return nil, errValidation
	}
	if input.MediaType == "video" && input.ContentType != "" && !strings.HasPrefix(input.ContentType, "video/") {
		return nil, errValidation
	}
	if input.MediaType == "photo" && input.ContentType != "" && !strings.HasPrefix(input.ContentType, "image/") {
		return nil, errValidation
	}

	s.Mu.Lock()
	defer s.Mu.Unlock()
	now := time.Now().UTC()
	visibility := visibilityPrivate
	if input.Visibility == visibilityPublic {
		visibility = visibilityPublic
	}
	bucket := "realestate-private"
	if visibility == visibilityPublic {
		bucket = "realestate-public"
	}
	path := input.StoragePath
	if path == "" {
		path = fmt.Sprintf("%s/%s/%s", visibility, ownerID, uuid.NewString())
	}
	asset := &MediaAsset{
		ID:            uuid.NewString(),
		OwnerUserID:   ownerID,
		PropertyID:    input.PropertyID,
		MediaType:     input.MediaType,
		Purpose:       input.Purpose,
		StorageBucket: bucket,
		StoragePath:   path,
		ContentType:   input.ContentType,
		SizeBytes:     input.SizeBytes,
		Checksum:      input.Checksum,
		Status:        "uploaded",
		Visibility:    visibility,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if visibility == visibilityPublic {
		asset.PublicURL = "https://cdn.example.com/" + path
	}
	s.MediaAssets[asset.ID] = asset
	if asset.MediaType == "video" {
		s.publishEventLocked(events.MediaVideoUploadedV1, map[string]any{"media_asset_id": asset.ID, "property_id": asset.PropertyID})
	}
	return asset, nil
}

func (s *Store) CreateUploadSession(ownerID string, input MediaInput) (*UploadSession, error) {
	if input.PropertyID != "" {
		listing := s.Listings[input.PropertyID]
		if listing == nil {
			return nil, errNotFound
		}
		if listing.OwnerUserID != ownerID {
			return nil, errForbidden
		}
	}
	if input.MediaType == "" || input.Purpose == "" {
		return nil, errValidation
	}

	s.Mu.Lock()
	defer s.Mu.Unlock()
	now := time.Now().UTC()
	expires := now.Add(30 * time.Minute)
	session := &UploadSession{
		ID:           uuid.NewString(),
		UserID:       ownerID,
		PropertyID:   input.PropertyID,
		MediaType:    input.MediaType,
		Purpose:      input.Purpose,
		StoragePath:  fmt.Sprintf("private/%s/uploads/%s", ownerID, uuid.NewString()),
		UploadStatus: "created",
		UploadURL:    "https://storage.example.com/mock-upload/" + uuid.NewString(),
		ExpiresAt:    &expires,
		CreatedAt:    now,
	}
	s.UploadSessions[session.ID] = session
	return session, nil
}
