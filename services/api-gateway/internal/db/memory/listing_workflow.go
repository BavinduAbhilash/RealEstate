package memory

import (
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) CreateListing(ownerID string, input ListingInput) (*Listing, error) {
	if input.Title == "" || input.PropertyType == "" || input.SaleOrRent == "" {
		return nil, errValidation
	}

	s.Mu.Lock()
	defer s.Mu.Unlock()

	now := time.Now().UTC()
	listing := &Listing{
		ID:                        uuid.NewString(),
		OwnerUserID:               ownerID,
		Slug:                      uniqueSlugLocked(s, input.Slug, input.Title),
		Title:                     input.Title,
		Description:               input.Description,
		PropertyType:              input.PropertyType,
		SaleOrRent:                input.SaleOrRent,
		Status:                    statusDraft,
		PriceLKR:                  input.PriceLKR,
		Bedrooms:                  input.Bedrooms,
		Bathrooms:                 input.Bathrooms,
		FloorAreaSQFT:             input.FloorAreaSQFT,
		LandSizePerches:           input.LandSizePerches,
		Floors:                    input.Floors,
		ParkingSpaces:             input.ParkingSpaces,
		FurnishedStatus:           input.FurnishedStatus,
		Country:                   defaultString(input.Country, "Sri Lanka"),
		Province:                  input.Province,
		District:                  input.District,
		City:                      input.City,
		Area:                      input.Area,
		AddressPrivate:            input.AddressPrivate,
		LatitudePrivate:           input.LatitudePrivate,
		LongitudePrivate:          input.LongitudePrivate,
		LatitudePublic:            input.LatitudePublic,
		LongitudePublic:           input.LongitudePublic,
		LocationPrivacy:           defaultString(input.LocationPrivacy, "approximate"),
		ExactLocationRevealPolicy: defaultString(input.ExactLocationRevealPolicy, "owner_approval"),
		Features:                  featureList(input.Features),
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}
	s.Listings[listing.ID] = listing
	s.ListingBySlug[listing.Slug] = listing.ID
	s.TrustScores[listing.ID] = &TrustScore{ID: uuid.NewString(), PropertyID: listing.ID, EmailVerified: true, Score: 10, UpdatedAt: now}
	return listing, nil
}

func (s *Store) OwnerListing(ownerID string, listingID string) (*Listing, error) {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	listing := s.Listings[listingID]
	if listing == nil {
		return nil, errNotFound
	}
	if listing.OwnerUserID != ownerID {
		return nil, errForbidden
	}
	return cloneListing(listing), nil
}

func (s *Store) ListOwnerListings(ownerID string) []*Listing {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	Listings := []*Listing{}
	for _, listing := range s.Listings {
		if listing.OwnerUserID == ownerID {
			Listings = append(Listings, cloneListing(listing))
		}
	}
	return Listings
}

func (s *Store) UpdateListingStatus(ownerID string, listingID string, status string, reason string) (*Listing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	listing := s.Listings[listingID]
	if listing == nil {
		return nil, errNotFound
	}
	if ownerID != "" && listing.OwnerUserID != ownerID {
		return nil, errForbidden
	}
	now := time.Now().UTC()
	listing.Status = status
	listing.RejectionReason = reason
	listing.UpdatedAt = now
	if status == statusPublished {
		listing.PublishedAt = &now
		for _, asset := range s.MediaAssets {
			if asset.PropertyID == listing.ID && asset.MediaType == "photo" {
				asset.Visibility = visibilityPublic
				asset.StorageBucket = "realestate-public"
				asset.PublicURL = "https://cdn.example.com/public/listings/" + listing.Slug + "/" + asset.ID
				asset.UpdatedAt = now
			}
		}
		for _, tour := range s.Tours {
			if tour.PropertyID == listing.ID && (tour.Status == statusTourReadyForReview || tour.Status == statusTourPublished) {
				tour.Status = statusTourPublished
				tour.PublishedAt = &now
				tour.UpdatedAt = now
				listing.AITourAvailable = true
				trust := s.ensureTrustLocked(listing.ID)
				trust.AITourAvailable = true
				trust.Score = calculateTrustScore(trust)
				trust.UpdatedAt = now
			}
		}
		s.publishEventLocked(events.ListingPublishedV1, map[string]any{"property_id": listing.ID})
	}
	return cloneListing(listing), nil
}
