package routes

import (
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/api-gateway/internal/auth"
)

func (s *Store) seed() {
	now := time.Now().UTC()
	owner := &User{ID: auth.MockOwnerUserID, ProviderUID: "dev-owner", Email: "owner@local.test", DisplayName: "Local Owner", Status: "active", Roles: []string{"OWNER"}, CreatedAt: now, UpdatedAt: now}
	ownerTwo := &User{ID: auth.MockOwnerTwoUserID, ProviderUID: "dev-owner2", Email: "owner2@local.test", DisplayName: "Second Owner", Status: "active", Roles: []string{"OWNER"}, CreatedAt: now, UpdatedAt: now}
	admin := &User{ID: auth.MockAdminUserID, ProviderUID: "dev-admin", Email: "admin@local.test", DisplayName: "Local Admin", Status: "active", Roles: []string{"ADMIN"}, CreatedAt: now, UpdatedAt: now}
	superAdmin := &User{ID: auth.MockSuperAdminUserID, ProviderUID: "dev-super-admin", Email: "super-admin@local.test", DisplayName: "Local Super Admin", Status: "active", Roles: []string{"SUPER_ADMIN"}, CreatedAt: now, UpdatedAt: now}
	s.users[owner.ID] = owner
	s.users[ownerTwo.ID] = ownerTwo
	s.users[admin.ID] = admin
	s.users[superAdmin.ID] = superAdmin

	publishedAt := now.Add(-48 * time.Hour)
	listing := &Listing{
		ID:                        "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		OwnerUserID:               owner.ID,
		Slug:                      "colombo-lake-house",
		Title:                     "Colombo Lake House",
		Description:               "Seller-direct family home with a published mock AI walkthrough.",
		PropertyType:              "house",
		SaleOrRent:                "sale",
		Status:                    statusPublished,
		PriceLKR:                  55000000,
		Bedrooms:                  4,
		Bathrooms:                 3,
		FloorAreaSQFT:             3200,
		LandSizePerches:           18,
		Floors:                    2,
		ParkingSpaces:             2,
		FurnishedStatus:           "semi_furnished",
		AITourAvailable:           true,
		Featured:                  true,
		Country:                   "Sri Lanka",
		Province:                  "Western",
		District:                  "Colombo",
		City:                      "Colombo",
		Area:                      "Borella",
		AddressPrivate:            "42 Lake View Road, Borella",
		LatitudePrivate:           6.9147,
		LongitudePrivate:          79.8778,
		LatitudePublic:            6.915,
		LongitudePublic:           79.878,
		LocationPrivacy:           "approximate",
		ExactLocationRevealPolicy: "owner_approval",
		Features:                  []Feature{{Key: "garden", Value: "yes"}, {Key: "backup_power", Value: "yes"}},
		CreatedAt:                 now.Add(-72 * time.Hour),
		UpdatedAt:                 now.Add(-24 * time.Hour),
		PublishedAt:               &publishedAt,
	}
	s.listings[listing.ID] = listing
	s.listingBySlug[listing.Slug] = listing.ID

	pending := &Listing{
		ID:                        "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
		OwnerUserID:               owner.ID,
		Slug:                      "kandy-hillside-villa",
		Title:                     "Kandy Hillside Villa",
		Description:               "Draft listing waiting for admin review.",
		PropertyType:              "villa",
		SaleOrRent:                "sale",
		Status:                    statusPendingReview,
		PriceLKR:                  42000000,
		Bedrooms:                  3,
		Bathrooms:                 2,
		Country:                   "Sri Lanka",
		Province:                  "Central",
		District:                  "Kandy",
		City:                      "Kandy",
		Area:                      "Aruppola",
		AddressPrivate:            "Private hillside address",
		LatitudePublic:            7.303,
		LongitudePublic:           80.635,
		LocationPrivacy:           "approximate",
		ExactLocationRevealPolicy: "owner_approval",
		CreatedAt:                 now.Add(-12 * time.Hour),
		UpdatedAt:                 now.Add(-6 * time.Hour),
	}
	s.listings[pending.ID] = pending
	s.listingBySlug[pending.Slug] = pending.ID

	photo := &MediaAsset{
		ID:            "cccccccc-cccc-cccc-cccc-cccccccccccc",
		OwnerUserID:   owner.ID,
		PropertyID:    listing.ID,
		MediaType:     "photo",
		Purpose:       "listing_photo",
		StorageBucket: "realestate-public",
		StoragePath:   "public/listings/colombo-lake-house/cover.jpg",
		PublicURL:     "https://cdn.example.com/public/listings/colombo-lake-house/cover.jpg",
		ContentType:   "image/jpeg",
		SizeBytes:     250000,
		Status:        "ready",
		Visibility:    visibilityPublic,
		CreatedAt:     now.Add(-48 * time.Hour),
		UpdatedAt:     now.Add(-48 * time.Hour),
	}
	s.mediaAssets[photo.ID] = photo

	video := &MediaAsset{
		ID:            "dddddddd-dddd-dddd-dddd-dddddddddddd",
		OwnerUserID:   owner.ID,
		PropertyID:    listing.ID,
		MediaType:     "video",
		Purpose:       "walkthrough_video",
		StorageBucket: "realestate-private",
		StoragePath:   "private/listings/colombo-lake-house/walkthrough.mp4",
		ContentType:   "video/mp4",
		SizeBytes:     80000000,
		Status:        "uploaded",
		Visibility:    visibilityPrivate,
		CreatedAt:     now.Add(-48 * time.Hour),
		UpdatedAt:     now.Add(-48 * time.Hour),
	}
	s.mediaAssets[video.ID] = video

	s.trustScores[listing.ID] = &TrustScore{
		ID:                    "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee",
		PropertyID:            listing.ID,
		PhoneVerified:         true,
		EmailVerified:         true,
		OwnerIdentityVerified: true,
		DocumentsUploaded:     true,
		LocationVerified:      true,
		AITourAvailable:       true,
		LawyerReviewed:        false,
		Score:                 80,
		UpdatedAt:             now.Add(-24 * time.Hour),
	}

	tourID := "ffffffff-ffff-ffff-ffff-ffffffffffff"
	roomID := "12121212-1212-1212-1212-121212121212"
	nodeA := "13131313-1313-1313-1313-131313131313"
	nodeB := "14141414-1414-1414-1414-141414141414"
	tour := &Tour{
		ID:                  tourID,
		PropertyID:          listing.ID,
		Slug:                "colombo-lake-house-tour",
		Status:              statusTourPublished,
		StartNodeID:         nodeA,
		ManifestStoragePath: "public/tours/colombo-lake-house-tour/tour_manifest.json",
		PublicAssetBaseURL:  "https://cdn.example.com/public/tours/colombo-lake-house-tour",
		CreatedAt:           now.Add(-48 * time.Hour),
		UpdatedAt:           now.Add(-24 * time.Hour),
		PublishedAt:         &publishedAt,
	}
	s.tours[tour.ID] = tour
	s.tourBySlug[tour.Slug] = tour.ID
	s.tourRooms[roomID] = &TourRoom{ID: roomID, TourID: tourID, Name: "Living Room", RoomType: "living_room", SortOrder: 1, CreatedAt: now, UpdatedAt: now}
	s.tourNodes[nodeA] = &TourNode{ID: nodeA, TourID: tourID, RoomID: roomID, NodeKey: "entrance", PositionX: 0, PositionY: 1.6, PositionZ: 0, RotationY: 90, ThumbnailURL: tour.PublicAssetBaseURL + "/thumbs/entrance.jpg", SortOrder: 1, CreatedAt: now, UpdatedAt: now}
	s.tourNodes[nodeB] = &TourNode{ID: nodeB, TourID: tourID, RoomID: roomID, NodeKey: "living-room", PositionX: 2, PositionY: 1.6, PositionZ: 0, RotationY: 90, ThumbnailURL: tour.PublicAssetBaseURL + "/thumbs/living-room.jpg", SortOrder: 2, CreatedAt: now, UpdatedAt: now}
	s.tourEdges["15151515-1515-1515-1515-151515151515"] = &TourEdge{ID: "15151515-1515-1515-1515-151515151515", TourID: tourID, FromNodeID: nodeA, ToNodeID: nodeB, EdgeType: "walk", CreatedAt: now}
	s.tourAssets["16161616-1616-1616-1616-161616161616"] = &TourAsset{ID: "16161616-1616-1616-1616-161616161616", TourID: tourID, AssetType: "gaussian_splat", StorageBucket: "realestate-public", StoragePath: "public/tours/colombo-lake-house-tour/assets/model.splat", PublicURL: tour.PublicAssetBaseURL + "/assets/model.splat", Format: "splat", SizeBytes: 1200000, CreatedAt: now}
	tour.Manifest = s.buildManifestLocked(tour)

	s.addNotificationLocked(owner.ID, "email", "sample.lead.digest", map[string]any{"property_id": listing.ID})
	s.publishEventLocked(events.ListingPublishedV1, map[string]any{"property_id": listing.ID})
}
