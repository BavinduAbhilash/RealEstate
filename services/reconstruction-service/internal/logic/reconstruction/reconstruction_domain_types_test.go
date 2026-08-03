package reconstruction

import "testing"

func TestPassingQualityReviewRequiresEveryDeclaredArea(t *testing.T) {
	review := QualityReview{
		Passed:             true,
		Score:              92,
		ExpectedAreaCount:  2,
		ExpectedFloors:     1,
		NavigationVerified: true,
		Areas: []AreaQualityCoverage{
			{Name: "living room", Floor: 1, Present: true, Recognizable: true, Navigable: true},
		},
	}
	if err := review.ValidateForPublication(); err == nil {
		t.Fatal("expected an incomplete room set to be rejected")
	}
}

func TestPassingQualityReviewRequiresEveryFloor(t *testing.T) {
	review := QualityReview{
		Passed:             true,
		Score:              92,
		ExpectedAreaCount:  2,
		ExpectedFloors:     2,
		NavigationVerified: true,
		Areas: []AreaQualityCoverage{
			{Name: "living room", Floor: 1, Present: true, Recognizable: true, Navigable: true},
			{Name: "kitchen", Floor: 1, Present: true, Recognizable: true, Navigable: true},
		},
	}
	if err := review.ValidateForPublication(); err == nil {
		t.Fatal("expected incomplete floor coverage to be rejected")
	}
}

func TestCompleteRecognizableNavigableCoveragePasses(t *testing.T) {
	review := QualityReview{
		Passed:             true,
		Score:              92,
		ExpectedAreaCount:  3,
		ExpectedFloors:     2,
		NavigationVerified: true,
		Areas: []AreaQualityCoverage{
			{Name: "living room", Floor: 1, Present: true, Recognizable: true, Navigable: true},
			{Name: "kitchen", Floor: 1, Present: true, Recognizable: true, Navigable: true},
			{Name: "bedroom", Floor: 2, Present: true, Recognizable: true, Navigable: true},
		},
	}
	if err := review.ValidateForPublication(); err != nil {
		t.Fatalf("expected complete coverage to pass: %v", err)
	}
}
