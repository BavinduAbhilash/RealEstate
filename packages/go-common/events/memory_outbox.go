package events

import (
	"context"
	"errors"
	"sync"
	"time"
)

type MemoryOutbox struct {
	mu      sync.Mutex
	records map[string]*OutboxRecord
	order   []string
}

func NewMemoryOutbox() *MemoryOutbox {
	return &MemoryOutbox{records: map[string]*OutboxRecord{}, order: []string{}}
}

func (o *MemoryOutbox) Add(ctx context.Context, envelope Envelope) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if envelope.EventID == "" {
		return errors.New("event id is required")
	}
	if _, exists := o.records[envelope.EventID]; exists {
		return nil
	}
	o.records[envelope.EventID] = &OutboxRecord{
		Envelope:    envelope,
		Status:      OutboxPending,
		AvailableAt: time.Now().UTC(),
	}
	o.order = append(o.order, envelope.EventID)
	return nil
}

func (o *MemoryOutbox) Pending(ctx context.Context, limit int, now time.Time) ([]OutboxRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if limit <= 0 {
		limit = 100
	}
	records := []OutboxRecord{}
	for _, id := range o.order {
		record := o.records[id]
		if record == nil || record.Status != OutboxPending || record.AvailableAt.After(now) {
			continue
		}
		records = append(records, *record)
		if len(records) >= limit {
			break
		}
	}
	return records, nil
}

func (o *MemoryOutbox) MarkProcessed(ctx context.Context, eventID string, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	record := o.records[eventID]
	if record == nil {
		return nil
	}
	record.Status = OutboxProcessed
	record.ProcessedAt = &now
	record.LastError = ""
	return nil
}

func (o *MemoryOutbox) MarkFailed(ctx context.Context, eventID string, message string, retryAt time.Time, maxAttempts int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	record := o.records[eventID]
	if record == nil {
		return nil
	}
	record.Attempts++
	record.LastError = message
	if maxAttempts > 0 && record.Attempts >= maxAttempts {
		record.Status = OutboxDeadLetter
		return nil
	}
	record.Status = OutboxPending
	record.AvailableAt = retryAt
	return nil
}

func (o *MemoryOutbox) Snapshot() []OutboxRecord {
	o.mu.Lock()
	defer o.mu.Unlock()
	records := make([]OutboxRecord, 0, len(o.order))
	for _, id := range o.order {
		if record := o.records[id]; record != nil {
			records = append(records, *record)
		}
	}
	return records
}
