package routes

import (
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

func (s *Store) createListing(ownerID string, input listingInput) (*Listing, error) {
	if input.Title == "" || input.PropertyType == "" || input.SaleOrRent == "" {
		return nil, errValidation
	}

	s.mu.Lock()
	defer s.mu.Unlock()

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
	s.listings[listing.ID] = listing
	s.listingBySlug[listing.Slug] = listing.ID
	s.trustScores[listing.ID] = &TrustScore{ID: uuid.NewString(), PropertyID: listing.ID, EmailVerified: true, Score: 10, UpdatedAt: now}
	return listing, nil
}

func (s *Store) ownerListing(ownerID string, listingID string) (*Listing, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	listing := s.listings[listingID]
	if listing == nil {
		return nil, errNotFound
	}
	if listing.OwnerUserID != ownerID {
		return nil, errForbidden
	}
	return cloneListing(listing), nil
}

func (s *Store) listOwnerListings(ownerID string) []*Listing {
	s.mu.RLock()
	defer s.mu.RUnlock()
	listings := []*Listing{}
	for _, listing := range s.listings {
		if listing.OwnerUserID == ownerID {
			listings = append(listings, cloneListing(listing))
		}
	}
	return listings
}

func (s *Store) updateListingStatus(ownerID string, listingID string, status string, reason string) (*Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	listing := s.listings[listingID]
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
		for _, asset := range s.mediaAssets {
			if asset.PropertyID == listing.ID && asset.MediaType == "photo" {
				asset.Visibility = visibilityPublic
				asset.StorageBucket = "realestate-public"
				asset.PublicURL = "https://cdn.example.com/public/listings/" + listing.Slug + "/" + asset.ID
				asset.UpdatedAt = now
			}
		}
		for _, tour := range s.tours {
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
