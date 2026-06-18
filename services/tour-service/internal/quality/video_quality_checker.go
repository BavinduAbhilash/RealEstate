package quality

import "context"

type VideoInput struct {
	ContentType    string
	SizeBytes      int64
	DurationSecond float64
	Width          int
	Height         int
}

type VideoResult struct {
	Passed   bool
	Score    float64
	Feedback []string
}

type VideoChecker interface {
	Check(ctx context.Context, input VideoInput) (*VideoResult, error)
}
