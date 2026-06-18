package events

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDispatcherProcessesEventOnce(t *testing.T) {
	ctx := context.Background()
	outbox := NewMemoryOutbox()
	envelope := NewEnvelope("event-1", LeadCreatedV1, "lead-service", map[string]any{"lead_id": "lead-1"})
	if err := outbox.Add(ctx, envelope); err != nil {
		t.Fatalf("add event: %v", err)
	}

	dispatcher := NewDispatcher(outbox, 3, time.Second)
	calls := 0
	dispatcher.Register(LeadCreatedV1, func(ctx context.Context, envelope Envelope) error {
		calls++
		return nil
	})

	now := time.Now().UTC()
	if err := dispatcher.DispatchPending(ctx, 10, now); err != nil {
		t.Fatalf("dispatch pending: %v", err)
	}
	if err := dispatcher.DispatchPending(ctx, 10, now.Add(time.Second)); err != nil {
		t.Fatalf("dispatch pending again: %v", err)
	}
	if calls != 1 {
		t.Fatalf("handler calls = %d, want 1", calls)
	}
	if got := outbox.Snapshot()[0].Status; got != OutboxProcessed {
		t.Fatalf("outbox status = %q", got)
	}
}

func TestDispatcherRetriesThenDeadLetters(t *testing.T) {
	ctx := context.Background()
	outbox := NewMemoryOutbox()
	envelope := NewEnvelope("event-2", PaymentSucceededV1, "payment-service", map[string]any{"payment_order_id": "order-1"})
	if err := outbox.Add(ctx, envelope); err != nil {
		t.Fatalf("add event: %v", err)
	}

	dispatcher := NewDispatcher(outbox, 2, time.Millisecond)
	dispatcher.Register(PaymentSucceededV1, func(ctx context.Context, envelope Envelope) error {
		return errors.New("temporary failure")
	})

	now := time.Now().UTC()
	if err := dispatcher.DispatchPending(ctx, 10, now); err != nil {
		t.Fatalf("dispatch first attempt: %v", err)
	}
	if got := outbox.Snapshot()[0].Status; got != OutboxPending {
		t.Fatalf("status after first attempt = %q", got)
	}
	if err := dispatcher.DispatchPending(ctx, 10, now.Add(time.Second)); err != nil {
		t.Fatalf("dispatch second attempt: %v", err)
	}
	record := outbox.Snapshot()[0]
	if record.Status != OutboxDeadLetter {
		t.Fatalf("status after second attempt = %q", record.Status)
	}
	if record.Attempts != 2 {
		t.Fatalf("attempts = %d, want 2", record.Attempts)
	}
}
