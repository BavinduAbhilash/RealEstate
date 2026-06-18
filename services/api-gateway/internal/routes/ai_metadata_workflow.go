package routes

import (
	"time"

	"github.com/google/uuid"
)

func (s *Store) generateAIMetadataLocked(listing *Listing, tour *Tour, now time.Time) {
	job := &AIJob{
		ID:            uuid.NewString(),
		PropertyID:    listing.ID,
		TourID:        tour.ID,
		JobType:       "listing_metadata",
		ProviderName:  "mock",
		Status:        "completed",
		InputPayload:  map[string]any{"title": listing.Title, "property_type": listing.PropertyType},
		OutputPayload: map[string]any{"buyer_summary": "Mock AI summary for " + listing.Title},
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.aiJobs[job.ID] = job
	metadata := &GeneratedMetadata{
		ID:           uuid.NewString(),
		PropertyID:   listing.ID,
		TourID:       tour.ID,
		MetadataType: "buyer_summary",
		LanguageCode: "en",
		Content: map[string]any{
			"title":         listing.Title,
			"description":   "AI-assisted mock description for " + listing.Title,
			"features":      []string{"natural light", "walkable layout", "seller direct"},
			"buyer_summary": "A mock AI-generated summary ready for owner review.",
		},
		Reviewed:  false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.generatedMetadata[metadata.ID] = metadata
	for _, lang := range []string{"si", "ta"} {
		translation := &GeneratedMetadata{
			ID:           uuid.NewString(),
			PropertyID:   listing.ID,
			TourID:       tour.ID,
			MetadataType: "translation",
			LanguageCode: lang,
			Content:      map[string]any{"title": listing.Title, "description": "Mock " + lang + " translation placeholder."},
			Reviewed:     false,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		s.generatedMetadata[translation.ID] = translation
	}
}
