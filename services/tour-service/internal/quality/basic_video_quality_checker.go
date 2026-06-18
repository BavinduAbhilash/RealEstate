package quality

import (
	"context"
	"strings"
)

type BasicVideoChecker struct {
	MinSizeBytes      int64
	MaxSizeBytes      int64
	MinDurationSecond float64
	MinWidth          int
	MinHeight         int
}

func (c BasicVideoChecker) Check(ctx context.Context, input VideoInput) (*VideoResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	minSize := c.MinSizeBytes
	if minSize <= 0 {
		minSize = 1024
	}
	maxSize := c.MaxSizeBytes
	if maxSize <= 0 {
		maxSize = 2_000_000_000
	}
	minDuration := c.MinDurationSecond
	if minDuration <= 0 {
		minDuration = 10
	}
	minWidth := c.MinWidth
	if minWidth <= 0 {
		minWidth = 720
	}
	minHeight := c.MinHeight
	if minHeight <= 0 {
		minHeight = 480
	}

	feedback := []string{}
	if !strings.HasPrefix(input.ContentType, "video/") {
		feedback = append(feedback, "Unsupported content type.")
	}
	if input.SizeBytes < minSize {
		feedback = append(feedback, "Video file is too small.")
	}
	if input.SizeBytes > maxSize {
		feedback = append(feedback, "Video file is too large.")
	}
	if input.DurationSecond > 0 && input.DurationSecond < minDuration {
		feedback = append(feedback, "Video is too short.")
	}
	if input.Width > 0 && input.Height > 0 && (input.Width < minWidth || input.Height < minHeight) {
		feedback = append(feedback, "Resolution is too low.")
	}
	if len(feedback) > 0 {
		return &VideoResult{Passed: false, Score: 25, Feedback: feedback}, nil
	}
	return &VideoResult{
		Passed: true,
		Score:  92,
		Feedback: []string{
			"Brightness check placeholder passed.",
			"Shake/blur check placeholder passed.",
		},
	}, nil
}
