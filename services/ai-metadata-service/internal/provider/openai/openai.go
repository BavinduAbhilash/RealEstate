package openai

import (
	"context"
	"errors"

	"github.com/cryptogate/realestate/services/ai-metadata-service/internal/provider"
)

type Provider struct {
	APIKey string
	Model  string
}

func (p Provider) GenerateListingDescription(ctx context.Context, input provider.ListingDescriptionInput) (*provider.ListingDescriptionOutput, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("OpenAI metadata provider is not configured yet")
}

func (p Provider) TranslateListing(ctx context.Context, input provider.TranslateListingInput) (*provider.TranslateListingOutput, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("OpenAI metadata provider is not configured yet")
}

func (p Provider) DetectRooms(ctx context.Context, input provider.RoomDetectionInput) (*provider.RoomDetectionOutput, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("OpenAI metadata provider is not configured yet")
}

func (p Provider) SuggestHotspots(ctx context.Context, input provider.HotspotSuggestionInput) (*provider.HotspotSuggestionOutput, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("OpenAI metadata provider is not configured yet")
}
