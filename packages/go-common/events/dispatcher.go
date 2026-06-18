package events

import (
	"context"
	"fmt"
	"time"
)

type Handler func(context.Context, Envelope) error

type Outbox interface {
	Pending(ctx context.Context, limit int, now time.Time) ([]OutboxRecord, error)
	MarkProcessed(ctx context.Context, eventID string, now time.Time) error
	MarkFailed(ctx context.Context, eventID string, message string, retryAt time.Time, maxAttempts int) error
}

type Dispatcher struct {
	outbox      Outbox
	handlers    map[string]Handler
	maxAttempts int
	retryDelay  time.Duration
	processed   map[string]struct{}
}

func NewDispatcher(outbox Outbox, maxAttempts int, retryDelay time.Duration) *Dispatcher {
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	if retryDelay <= 0 {
		retryDelay = time.Second
	}
	return &Dispatcher{
		outbox:      outbox,
		handlers:    map[string]Handler{},
		maxAttempts: maxAttempts,
		retryDelay:  retryDelay,
		processed:   map[string]struct{}{},
	}
}

func (d *Dispatcher) Register(eventType string, handler Handler) {
	d.handlers[eventType] = handler
}

func (d *Dispatcher) DispatchPending(ctx context.Context, limit int, now time.Time) error {
	records, err := d.outbox.Pending(ctx, limit, now)
	if err != nil {
		return err
	}
	for _, record := range records {
		if _, alreadyProcessed := d.processed[record.Envelope.EventID]; alreadyProcessed {
			if err := d.outbox.MarkProcessed(ctx, record.Envelope.EventID, now); err != nil {
				return err
			}
			continue
		}
		handler := d.handlers[record.Envelope.EventType]
		if handler == nil {
			if err := d.outbox.MarkFailed(ctx, record.Envelope.EventID, "no handler registered", now.Add(d.retryDelay), d.maxAttempts); err != nil {
				return err
			}
			continue
		}
		if err := handler(ctx, record.Envelope); err != nil {
			if markErr := d.outbox.MarkFailed(ctx, record.Envelope.EventID, err.Error(), now.Add(d.retryDelay), d.maxAttempts); markErr != nil {
				return markErr
			}
			continue
		}
		d.processed[record.Envelope.EventID] = struct{}{}
		if err := d.outbox.MarkProcessed(ctx, record.Envelope.EventID, now); err != nil {
			return fmt.Errorf("mark event processed: %w", err)
		}
	}
	return nil
}
