package reconstruction

import "testing"

func TestCapturePreflightRejectsShortDisconnectedHomeVideo(t *testing.T) {
	result := EvaluateCapturePreflight(CapturePreflightInput{
		DurationSeconds: 35,
		Width:           1080, Height: 1920, FramesPerSecond: 30, BitrateBits: 15_000_000,
		OriginalFile: true, ExpectedFloors: 1,
		Areas: []CaptureArea{
			{Name: "living room", Floor: 1, DurationSeconds: 20, Loops: 1},
			{Name: "separate room", Floor: 1, DurationSeconds: 15, Loops: 1},
		},
	})
	if result.Passed || len(result.Issues) < 3 {
		t.Fatalf("expected incomplete capture to fail: %#v", result)
	}
}

func TestCapturePreflightAcceptsConnectedFloorByFloorCoverage(t *testing.T) {
	result := EvaluateCapturePreflight(CapturePreflightInput{
		DurationSeconds: 500,
		Width:           1080, Height: 1920, FramesPerSecond: 30, BitrateBits: 15_000_000,
		OriginalFile: true, ExpectedFloors: 2,
		Areas: []CaptureArea{
			{Name: "living room", Floor: 1, DurationSeconds: 130, Loops: 3},
			{Name: "stairs", Floor: 1, DurationSeconds: 120, Loops: 3},
			{Name: "upstairs hall", Floor: 2, DurationSeconds: 120, Loops: 3},
		},
		Transitions: []CaptureTransition{
			{FromArea: "living room", ToArea: "stairs", Continuous: true},
			{FromArea: "stairs", ToArea: "upstairs hall", Continuous: true},
		},
	})
	if !result.Passed {
		t.Fatalf("expected complete capture to pass: %#v", result)
	}
}
