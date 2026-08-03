package reconstruction

import (
	"fmt"
	"strings"
	"time"
)

type TourJobForReconstruction struct {
	TourJobID         string
	PropertyID        string
	VideoMediaAssetID string
	VideoStoragePath  string
	Purpose           string
}

type ProviderJob struct {
	ID            string    `json:"id"`
	TourJobID     string    `json:"tour_job_id"`
	ProviderName  string    `json:"provider_name"`
	ProviderJobID string    `json:"provider_job_id"`
	Status        string    `json:"status"`
	ErrorMessage  string    `json:"error_message,omitempty"`
	TourStatus    string    `json:"tour_status"`
	QualityScore  float64   `json:"quality_score"`
	FailureReason string    `json:"failure_reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type QualityReview struct {
	Passed             bool                  `json:"passed"`
	Score              float64               `json:"score"`
	ExpectedAreaCount  int                   `json:"expected_area_count"`
	ExpectedFloors     int                   `json:"expected_floors"`
	NavigationVerified bool                  `json:"navigation_verified"`
	Areas              []AreaQualityCoverage `json:"areas"`
	Reasons            []string              `json:"reasons"`
}

type AreaQualityCoverage struct {
	Name         string `json:"name"`
	Floor        int    `json:"floor"`
	Present      bool   `json:"present"`
	Recognizable bool   `json:"recognizable"`
	Navigable    bool   `json:"navigable"`
}

// ValidateForPublication keeps a provider's "completed" response from being
// mistaken for a complete property tour. Failed reviews may be recorded with
// partial coverage, while passing reviews must prove every declared area and
// floor is present, recognizable, and reachable in the browser.
func (review QualityReview) ValidateForPublication() error {
	if review.Score < 0 || review.Score > 100 {
		return fmt.Errorf("quality score must be between 0 and 100")
	}
	if !review.Passed {
		return nil
	}
	if review.Score < 85 {
		return fmt.Errorf("quality score must be at least 85 to pass")
	}
	if review.ExpectedAreaCount < 1 {
		return fmt.Errorf("expected_area_count must be at least 1")
	}
	if review.ExpectedFloors < 1 {
		return fmt.Errorf("expected_floors must be at least 1")
	}
	if len(review.Areas) < review.ExpectedAreaCount {
		return fmt.Errorf("coverage is incomplete: expected %d areas, received %d", review.ExpectedAreaCount, len(review.Areas))
	}
	if !review.NavigationVerified {
		return fmt.Errorf("browser navigation must be verified")
	}
	areaNames := make(map[string]struct{}, len(review.Areas))
	coveredFloors := make(map[int]struct{}, review.ExpectedFloors)
	for _, area := range review.Areas {
		name := strings.ToLower(strings.TrimSpace(area.Name))
		if name == "" {
			return fmt.Errorf("every covered area requires a name")
		}
		if _, duplicate := areaNames[name]; duplicate {
			return fmt.Errorf("covered area %q is duplicated", area.Name)
		}
		areaNames[name] = struct{}{}
		if area.Floor < 1 || area.Floor > review.ExpectedFloors {
			return fmt.Errorf("covered area %q has invalid floor %d", area.Name, area.Floor)
		}
		coveredFloors[area.Floor] = struct{}{}
		if !area.Present || !area.Recognizable || !area.Navigable {
			return fmt.Errorf("covered area %q must be present, recognizable, and navigable", area.Name)
		}
	}
	if len(coveredFloors) != review.ExpectedFloors {
		return fmt.Errorf("floor coverage is incomplete: expected %d floors, verified %d", review.ExpectedFloors, len(coveredFloors))
	}
	return nil
}

type ValidatedAsset struct {
	Type        string `json:"type"`
	Format      string `json:"format"`
	StoragePath string `json:"storage_path"`
	PublicURL   string `json:"public_url"`
	SizeBytes   int64  `json:"size_bytes"`
}

type AssetPromotion struct {
	PublicAssetBaseURL string           `json:"public_asset_base_url"`
	Assets             []ValidatedAsset `json:"assets"`
}
