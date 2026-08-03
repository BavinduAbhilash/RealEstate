package workers

import (
	"context"
	"testing"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/tour-service/internal/quality"
)

type fakeQualityRunner struct {
	tourJobID string
}

func (f *fakeQualityRunner) RunQualityCheck(ctx context.Context, tourJobID string, checker quality.VideoChecker) error {
	f.tourJobID = tourJobID
	return nil
}

func TestProcessOnceRunsQualityCheckForRequestedEvent(t *testing.T) {
	outbox := events.NewMemoryOutbox()
	event := events.Envelope{
		EventID:   "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		EventType: events.VideoQualityCheckRequestedV1,
		Producer:  "tour-service",
		Payload:   map[string]any{"tour_job_id": "job-1"},
	}
	if err := outbox.Add(context.Background(), event); err != nil {
		t.Fatalf("add event: %v", err)
	}

	runner := &fakeQualityRunner{}
	if err := New(outbox, runner, quality.BasicVideoChecker{}).ProcessOnce(context.Background()); err != nil {
		t.Fatalf("process once: %v", err)
	}
	if runner.tourJobID != "job-1" {
		t.Fatalf("tour job id = %q", runner.tourJobID)
	}
	records := outbox.Snapshot()
	if len(records) != 1 || records[0].Status != events.OutboxProcessed {
		t.Fatalf("outbox records = %#v", records)
	}
}
