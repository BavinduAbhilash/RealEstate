package workers

import (
	"context"
	"testing"

	"github.com/cryptogate/realestate/packages/go-common/events"
)

type fakeReconstructionStarter struct {
	seen []events.Envelope
}

func (f *fakeReconstructionStarter) StartForPaymentEvent(ctx context.Context, envelope events.Envelope) error {
	f.seen = append(f.seen, envelope)
	return nil
}

func TestProcessOnceHandlesPaymentSucceededEvent(t *testing.T) {
	outbox := events.NewMemoryOutbox()
	event := events.Envelope{
		EventID:   "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		EventType: events.PaymentSucceededV1,
		Producer:  "payment-service",
		Payload:   map[string]any{"payment_order_id": "order-1", "purpose": "ai_tour"},
	}
	if err := outbox.Add(context.Background(), event); err != nil {
		t.Fatalf("add event: %v", err)
	}

	starter := &fakeReconstructionStarter{}
	if err := New(outbox, starter).ProcessOnce(context.Background()); err != nil {
		t.Fatalf("process once: %v", err)
	}
	if len(starter.seen) != 1 || starter.seen[0].EventType != events.PaymentSucceededV1 {
		t.Fatalf("seen events = %#v", starter.seen)
	}
	records := outbox.Snapshot()
	if len(records) != 1 || records[0].Status != events.OutboxProcessed {
		t.Fatalf("outbox records = %#v", records)
	}
}
