package provider

import "context"

type ListingDescriptionInput struct {
	PropertyID string
	Language   string
	Facts      map[string]string
}

type ListingDescriptionOutput struct {
	Title       string
	Description string
	Features    []string
}

type TranslateListingInput struct {
	PropertyID string
	SourceText string
	TargetLang string
}

type TranslateListingOutput struct {
	TranslatedText string
}

type RoomDetectionInput struct {
	TourID    string
	FrameURIs []string
}

type RoomDetectionOutput struct {
	Rooms []DetectedRoom
}

type DetectedRoom struct {
	Name string
	Type string
}

type HotspotSuggestionInput struct {
	TourID string
	Rooms  []DetectedRoom
}

type HotspotSuggestionOutput struct {
	Hotspots []SuggestedHotspot
}

type SuggestedHotspot struct {
	Label string
	Type  string
}

type AIMetadataProvider interface {
	GenerateListingDescription(ctx context.Context, input ListingDescriptionInput) (*ListingDescriptionOutput, error)
	TranslateListing(ctx context.Context, input TranslateListingInput) (*TranslateListingOutput, error)
	DetectRooms(ctx context.Context, input RoomDetectionInput) (*RoomDetectionOutput, error)
	SuggestHotspots(ctx context.Context, input HotspotSuggestionInput) (*HotspotSuggestionOutput, error)
}
