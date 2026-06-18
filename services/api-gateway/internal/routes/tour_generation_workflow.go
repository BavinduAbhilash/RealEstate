package routes

import (
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) createTourJob(ownerID string, propertyID string, input tourJobInput) (*TourJob, *PaymentOrder, error) {
	if input.VideoMediaAssetID == "" {
		return nil, nil, errValidation
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	listing := s.listings[propertyID]
	if listing == nil {
		return nil, nil, errNotFound
	}
	if listing.OwnerUserID != ownerID {
		return nil, nil, errForbidden
	}
	asset := s.mediaAssets[input.VideoMediaAssetID]
	if asset == nil || asset.PropertyID != propertyID || asset.OwnerUserID != ownerID || asset.MediaType != "video" {
		return nil, nil, errValidation
	}

	now := time.Now().UTC()
	job := &TourJob{
		ID:                uuid.NewString(),
		PropertyID:        propertyID,
		VideoMediaAssetID: asset.ID,
		Status:            statusTourQualityChecking,
		CreatedBy:         ownerID,
		CreatedAt:         now,
		UpdatedAt:         now,
		StartedAt:         &now,
	}
	s.tourJobs[job.ID] = job

	if !strings.HasPrefix(asset.ContentType, "video/") || asset.SizeBytes < 1024 {
		job.Status = statusTourQualityFailed
		job.QualityScore = 20
		job.FailureReason = "Video failed mock quality check: unsupported type or file too small."
		job.UpdatedAt = now
		s.publishEventLocked(events.VideoQualityCheckFailedV1, map[string]any{"tour_job_id": job.ID, "reason": job.FailureReason})
		return job, nil, nil
	}

	order := &PaymentOrder{
		ID:              uuid.NewString(),
		UserID:          ownerID,
		PropertyID:      propertyID,
		Purpose:         "ai_tour",
		Amount:          defaultTourPaymentAmount,
		Currency:        "LKR",
		Status:          statusPaymentPending,
		Provider:        "mock",
		ProviderOrderID: "mock_order_" + uuid.NewString(),
		Metadata:        map[string]any{"tour_job_id": job.ID},
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.paymentOrders[order.ID] = order
	job.Status = statusTourPaymentRequired
	job.QualityScore = 92
	job.PaymentOrderID = order.ID
	job.UpdatedAt = now
	s.publishEventLocked(events.VideoQualityCheckPassedV1, map[string]any{"tour_job_id": job.ID})
	s.publishEventLocked(events.PaymentOrderCreatedV1, map[string]any{"payment_order_id": order.ID, "tour_job_id": job.ID})
	return job, order, nil
}

func (s *Store) completeTourPipelineLocked(order *PaymentOrder, now time.Time) {
	var job *TourJob
	for _, candidate := range s.tourJobs {
		if candidate.PaymentOrderID == order.ID {
			job = candidate
			break
		}
	}
	if job == nil {
		return
	}
	job.Status = statusTourPaid
	job.UpdatedAt = now
	s.publishEventLocked(events.TourGenerationRequestedV1, map[string]any{"tour_job_id": job.ID})
	job.Status = statusTourQueued
	job.UpdatedAt = now
	job.Status = statusTourReconstructing
	job.UpdatedAt = now

	providerJob := &ReconstructionJob{
		ID:              uuid.NewString(),
		TourJobID:       job.ID,
		ProviderName:    "mock",
		ProviderJobID:   "mock_reconstruction_" + uuid.NewString(),
		Status:          "completed",
		RequestPayload:  map[string]any{"video_media_asset_id": job.VideoMediaAssetID},
		ResponsePayload: map[string]any{"assets": []string{"model.splat", "preview.jpg", "camera_path.json"}},
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.reconstructionJobs[providerJob.ID] = providerJob
	s.publishEventLocked(events.ReconstructionJobCreatedV1, map[string]any{"tour_job_id": job.ID, "provider_job_id": providerJob.ProviderJobID})
	s.publishEventLocked(events.ReconstructionCompletedV1, map[string]any{"tour_job_id": job.ID, "provider_job_id": providerJob.ProviderJobID})

	job.Status = statusTourManifest
	job.UpdatedAt = now
	listing := s.listings[job.PropertyID]
	if listing == nil {
		return
	}
	tour := s.tourForPropertyLocked(listing, now)
	modelURL := tour.PublicAssetBaseURL + "/assets/model.splat"
	asset := &TourAsset{ID: uuid.NewString(), TourID: tour.ID, AssetType: "gaussian_splat", StorageBucket: "realestate-public", StoragePath: "public/tours/" + tour.Slug + "/assets/model.splat", PublicURL: modelURL, Format: "splat", SizeBytes: 1500000, CreatedAt: now}
	s.tourAssets[asset.ID] = asset

	roomEntrance := &TourRoom{ID: uuid.NewString(), TourID: tour.ID, Name: "Entrance", RoomType: "entrance", SortOrder: 1, CreatedAt: now, UpdatedAt: now}
	roomLiving := &TourRoom{ID: uuid.NewString(), TourID: tour.ID, Name: "Living Room", RoomType: "living_room", SortOrder: 2, CreatedAt: now, UpdatedAt: now}
	s.tourRooms[roomEntrance.ID] = roomEntrance
	s.tourRooms[roomLiving.ID] = roomLiving
	nodeEntrance := &TourNode{ID: uuid.NewString(), TourID: tour.ID, RoomID: roomEntrance.ID, NodeKey: "node_entrance", PositionX: 0, PositionY: 1.6, PositionZ: 0, RotationY: 90, ThumbnailURL: tour.PublicAssetBaseURL + "/thumbs/node_entrance.jpg", SortOrder: 1, CreatedAt: now, UpdatedAt: now}
	nodeLiving := &TourNode{ID: uuid.NewString(), TourID: tour.ID, RoomID: roomLiving.ID, NodeKey: "node_living_1", PositionX: 2, PositionY: 1.6, PositionZ: 1, RotationY: 120, ThumbnailURL: tour.PublicAssetBaseURL + "/thumbs/node_living_1.jpg", SortOrder: 2, CreatedAt: now, UpdatedAt: now}
	s.tourNodes[nodeEntrance.ID] = nodeEntrance
	s.tourNodes[nodeLiving.ID] = nodeLiving
	edge := &TourEdge{ID: uuid.NewString(), TourID: tour.ID, FromNodeID: nodeEntrance.ID, ToNodeID: nodeLiving.ID, EdgeType: "walk", CreatedAt: now}
	s.tourEdges[edge.ID] = edge
	hotspot := &TourHotspot{ID: uuid.NewString(), TourID: tour.ID, NodeID: nodeLiving.ID, Label: "Natural light", Description: "Mock AI hotspot suggestion.", HotspotType: "feature", PositionX: 1, PositionY: 1.5, PositionZ: 0.5, CreatedAt: now, UpdatedAt: now}
	s.tourHotspots[hotspot.ID] = hotspot
	tour.StartNodeID = nodeEntrance.ID
	tour.ManifestStoragePath = "public/tours/" + tour.Slug + "/tour_manifest.json"
	tour.Manifest = s.buildManifestLocked(tour)
	tour.Status = statusTourReadyForReview
	tour.UpdatedAt = now
	listing.AITourAvailable = true
	trust := s.ensureTrustLocked(listing.ID)
	trust.AITourAvailable = true
	trust.Score = calculateTrustScore(trust)
	trust.UpdatedAt = now
	job.Status = statusTourReadyForReview
	job.CompletedAt = &now
	job.UpdatedAt = now
	s.generateAIMetadataLocked(listing, tour, now)
	s.publishEventLocked(events.WalkingPointsGeneratedV1, map[string]any{"tour_id": tour.ID})
	s.publishEventLocked(events.AIMetadataCompletedV1, map[string]any{"tour_id": tour.ID, "property_id": listing.ID})
	s.publishEventLocked(events.TourReadyForReviewV1, map[string]any{"tour_job_id": job.ID, "tour_id": tour.ID})
	s.addNotificationLocked(order.UserID, "email", "tour.ready_for_review.v1", map[string]any{"tour_id": tour.ID, "property_id": listing.ID})
}

func (s *Store) tourForPropertyLocked(listing *Listing, now time.Time) *Tour {
	for _, tour := range s.tours {
		if tour.PropertyID == listing.ID {
			return tour
		}
	}
	slug := uniqueTourSlugLocked(s, listing.Slug+"-tour")
	tour := &Tour{
		ID:                 uuid.NewString(),
		PropertyID:         listing.ID,
		Slug:               slug,
		Status:             "draft",
		PublicAssetBaseURL: "https://cdn.example.com/public/tours/" + slug,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	s.tours[tour.ID] = tour
	s.tourBySlug[tour.Slug] = tour.ID
	return tour
}
