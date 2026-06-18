package quality

import (
	"context"
	"testing"
)

func TestBasicVideoCheckerPassesGoodMockVideo(t *testing.T) {
	result, err := (BasicVideoChecker{}).Check(context.Background(), VideoInput{
		ContentType:    "video/mp4",
		SizeBytes:      10_000_000,
		DurationSecond: 60,
		Width:          1920,
		Height:         1080,
	})
	if err != nil {
		t.Fatalf("check video: %v", err)
	}
	if !result.Passed || result.Score <= 0 {
		t.Fatalf("result = %#v", result)
	}
}

func TestBasicVideoCheckerFailsBadVideoWithFeedback(t *testing.T) {
	result, err := (BasicVideoChecker{}).Check(context.Background(), VideoInput{
		ContentType: "image/jpeg",
		SizeBytes:   100,
	})
	if err != nil {
		t.Fatalf("check video: %v", err)
	}
	if result.Passed || len(result.Feedback) == 0 {
		t.Fatalf("result = %#v", result)
	}
}
