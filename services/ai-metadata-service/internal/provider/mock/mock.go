package mock

import (
	"context"

	"github.com/cryptogate/realestate/services/ai-metadata-service/internal/provider"
)

type Provider struct{}

func (Provider) GenerateListingDescription(ctx context.Context, input provider.ListingDescriptionInput) (*provider.ListingDescriptionOutput, error) {
	_, _ = ctx, input
	return &provider.ListingDescriptionOutput{
		Title:       "Comfortable Sri Lankan Property",
		Description: "A locally generated mock listing description for owner review.",
		Features:    []string{"walkable tour ready", "owner direct listing", "verified media"},
	}, nil
}

func (Provider) TranslateListing(ctx context.Context, input provider.TranslateListingInput) (*provider.TranslateListingOutput, error) {
	_, _ = ctx, input
	return &provider.TranslateListingOutput{TranslatedText: input.SourceText}, nil
}

func (Provider) DetectRooms(ctx context.Context, input provider.RoomDetectionInput) (*provider.RoomDetectionOutput, error) {
	_, _ = ctx, input
	return &provider.RoomDetectionOutput{
		Rooms: []provider.DetectedRoom{
			{Name: "Living Room", Type: "living_room"},
			{Name: "Kitchen", Type: "kitchen"},
		},
	}, nil
}

func (Provider) SuggestHotspots(ctx context.Context, input provider.HotspotSuggestionInput) (*provider.HotspotSuggestionOutput, error) {
	_, _ = ctx, input
	return &provider.HotspotSuggestionOutput{
		Hotspots: []provider.SuggestedHotspot{
			{Label: "Large front window", Type: "feature"},
			{Label: "Main entrance", Type: "navigation"},
		},
	}, nil
}
