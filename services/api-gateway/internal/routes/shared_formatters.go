package routes

import (
	"fmt"
	"sort"
	"strings"
)

func defaultString(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func featureList(features map[string]string) []Feature {
	result := make([]Feature, 0, len(features))
	for key, value := range features {
		result = append(result, Feature{Key: key, Value: value})
	}
	sort.Slice(result, func(i int, j int) bool { return result[i].Key < result[j].Key })
	return result
}

func uniqueSlugLocked(s *Store, preferred string, title string) string {
	base := slugify(defaultString(preferred, title))
	if base == "" {
		base = "listing"
	}
	slug := base
	i := 2
	for {
		if _, exists := s.listingBySlug[slug]; !exists {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i)
		i++
	}
}

func uniqueTourSlugLocked(s *Store, preferred string) string {
	base := slugify(preferred)
	if base == "" {
		base = "tour"
	}
	slug := base
	i := 2
	for {
		if _, exists := s.tourBySlug[slug]; !exists {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i)
		i++
	}
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func validPaymentPurpose(purpose string) bool {
	switch purpose {
	case "verified_listing", "ai_tour", "featured_listing", "subscription", "credit_package", "manual_invoice":
		return true
	default:
		return false
	}
}

func amountForPurpose(purpose string) float64 {
	switch purpose {
	case "verified_listing":
		return defaultVerificationAmount
	case "ai_tour":
		return defaultTourPaymentAmount
	case "featured_listing":
		return defaultFeaturedAmount
	case "subscription":
		return defaultSubscriptionAmount
	case "credit_package":
		return defaultCreditPackageAmount
	default:
		return defaultCreditPackageAmount
	}
}
