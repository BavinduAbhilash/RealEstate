package routes

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func (s *Store) publicListingDTO(listing *Listing) map[string]any {
	media := []MediaAsset{}
	for _, asset := range s.mediaAssets {
		if asset.PropertyID == listing.ID && asset.Visibility == visibilityPublic && asset.MediaType == "photo" {
			copyAsset := *asset
			copyAsset.OwnerUserID = ""
			copyAsset.StoragePath = ""
			media = append(media, copyAsset)
		}
	}
	sort.Slice(media, func(i int, j int) bool { return media[i].CreatedAt.Before(media[j].CreatedAt) })
	return map[string]any{
		"id":                           listing.ID,
		"slug":                         listing.Slug,
		"title":                        listing.Title,
		"description":                  listing.Description,
		"property_type":                listing.PropertyType,
		"sale_or_rent":                 listing.SaleOrRent,
		"status":                       listing.Status,
		"price_lkr":                    listing.PriceLKR,
		"bedrooms":                     listing.Bedrooms,
		"bathrooms":                    listing.Bathrooms,
		"floor_area_sqft":              listing.FloorAreaSQFT,
		"land_size_perches":            listing.LandSizePerches,
		"floors":                       listing.Floors,
		"parking_spaces":               listing.ParkingSpaces,
		"furnished_status":             listing.FurnishedStatus,
		"ai_tour_available":            listing.AITourAvailable,
		"featured":                     listing.Featured,
		"country":                      listing.Country,
		"province":                     listing.Province,
		"district":                     listing.District,
		"city":                         listing.City,
		"area":                         listing.Area,
		"latitude_public":              listing.LatitudePublic,
		"longitude_public":             listing.LongitudePublic,
		"location_privacy":             listing.LocationPrivacy,
		"exact_location_reveal_policy": listing.ExactLocationRevealPolicy,
		"features":                     listing.Features,
		"media":                        media,
		"trust_score":                  s.trustScores[listing.ID],
		"created_at":                   listing.CreatedAt,
		"updated_at":                   listing.UpdatedAt,
		"published_at":                 listing.PublishedAt,
	}
}

func (s *Store) searchListings(query map[string][]string) []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	results := []map[string]any{}
	for _, listing := range s.listings {
		if listing.Status != statusPublished {
			continue
		}
		if !matchesString(query, "district", listing.District) ||
			!matchesString(query, "city", listing.City) ||
			!matchesString(query, "area", listing.Area) ||
			!matchesString(query, "property_type", listing.PropertyType) ||
			!matchesString(query, "sale_or_rent", listing.SaleOrRent) {
			continue
		}
		if !matchesBool(query, "ai_tour_available", listing.AITourAvailable) {
			continue
		}
		if !matchesMin(query, "price_min", listing.PriceLKR) ||
			!matchesMax(query, "price_max", listing.PriceLKR) ||
			!matchesMinInt(query, "bedrooms", listing.Bedrooms) ||
			!matchesMinInt(query, "bathrooms", listing.Bathrooms) {
			continue
		}
		if raw := first(query, "verified_owner"); raw == "true" {
			trust := s.trustScores[listing.ID]
			if trust == nil || !trust.OwnerIdentityVerified {
				continue
			}
		}
		results = append(results, s.publicListingDTO(listing))
	}

	switch first(query, "sort") {
	case "price_low_to_high":
		sort.Slice(results, func(i int, j int) bool {
			return numberFromMap(results[i], "price_lkr") < numberFromMap(results[j], "price_lkr")
		})
	case "price_high_to_low":
		sort.Slice(results, func(i int, j int) bool {
			return numberFromMap(results[i], "price_lkr") > numberFromMap(results[j], "price_lkr")
		})
	default:
		sort.Slice(results, func(i int, j int) bool {
			featuredI, _ := results[i]["featured"].(bool)
			featuredJ, _ := results[j]["featured"].(bool)
			if featuredI != featuredJ {
				return featuredI
			}
			timeI, _ := results[i]["created_at"].(time.Time)
			timeJ, _ := results[j]["created_at"].(time.Time)
			return timeI.After(timeJ)
		})
	}
	return results
}

func matchesString(query map[string][]string, key string, value string) bool {
	raw := first(query, key)
	return raw == "" || strings.EqualFold(raw, value)
}

func matchesBool(query map[string][]string, key string, value bool) bool {
	raw := first(query, key)
	if raw == "" {
		return true
	}
	return (raw == "true" && value) || (raw == "false" && !value)
}

func matchesMin(query map[string][]string, key string, value float64) bool {
	var parsed float64
	raw := first(query, key)
	if raw == "" {
		return true
	}
	_, err := fmt.Sscanf(raw, "%f", &parsed)
	return err != nil || value >= parsed
}

func matchesMax(query map[string][]string, key string, value float64) bool {
	var parsed float64
	raw := first(query, key)
	if raw == "" {
		return true
	}
	_, err := fmt.Sscanf(raw, "%f", &parsed)
	return err != nil || value <= parsed
}

func matchesMinInt(query map[string][]string, key string, value int) bool {
	var parsed int
	raw := first(query, key)
	if raw == "" {
		return true
	}
	_, err := fmt.Sscanf(raw, "%d", &parsed)
	return err != nil || value >= parsed
}

func first(query map[string][]string, key string) string {
	values := query[key]
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func numberFromMap(values map[string]any, key string) float64 {
	switch value := values[key].(type) {
	case float64:
		return value
	case int:
		return float64(value)
	default:
		return 0
	}
}
