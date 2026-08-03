package workers

import (
	"context"
	"testing"

	"github.com/cryptogate/realestate/packages/go-common/events"
)

type fakeGenerator struct {
	seen []events.Envelope
}

func (f *fakeGenerator) GenerateForWalkingEvent(ctx context.Context, envelope events.Envelope) error {
	f.seen = append(f.seen, envelope)
	return nil
}

func TestProcessOnceHandlesWalkingPointsGeneratedEvent(t *testing.T) {
	outbox := events.NewMemoryOutbox()
	event := events.Envelope{
		EventID:   "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		EventType: events.WalkingPointsGeneratedV1,
		Producer:  "walking-point-service",
		Payload:   map[string]any{"tour_id": "tour-1", "property_id": "property-1"},
	}
	if err := outbox.Add(context.Background(), event); err != nil {
		t.Fatalf("add event: %v", err)
	}

	generator := &fakeGenerator{}
	if err := New(outbox, generator).ProcessOnce(context.Background()); err != nil {
		t.Fatalf("process once: %v", err)
	}
	if len(generator.seen) != 1 || generator.seen[0].EventType != events.WalkingPointsGeneratedV1 {
		t.Fatalf("seen events = %#v", generator.seen)
	}
	records := outbox.Snapshot()
	if len(records) != 1 || records[0].Status != events.OutboxProcessed {
		t.Fatalf("outbox records = %#v", records)
	}
}
