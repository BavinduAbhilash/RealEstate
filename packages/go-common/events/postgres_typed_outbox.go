package events

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type PostgresTypedOutbox struct {
	db         *sql.DB
	eventTypes []string
	base       *PostgresOutbox
}

func NewPostgresTypedOutbox(db *sql.DB, eventTypes []string) *PostgresTypedOutbox {
	return &PostgresTypedOutbox{db: db, eventTypes: eventTypes, base: NewPostgresOutbox(db)}
}

func (o *PostgresTypedOutbox) Pending(ctx context.Context, limit int, now time.Time) ([]OutboxRecord, error) {
	if len(o.eventTypes) == 0 {
		return []OutboxRecord{}, nil
	}
	if limit <= 0 {
		limit = 100
	}
	args := []any{OutboxPending, now, limit}
	placeholders := make([]string, 0, len(o.eventTypes))
	for _, eventType := range o.eventTypes {
		args = append(args, eventType)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	rows, err := o.db.QueryContext(ctx, `
		SELECT event_id, event_type, occurred_at, producer, payload, status, attempts, last_error, available_at, processed_at
		FROM notification.event_outbox
		WHERE status = $1 AND available_at <= $2 AND event_type IN (`+strings.Join(placeholders, ",")+`)
		ORDER BY occurred_at ASC
		LIMIT $3
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("select typed pending outbox events: %w", err)
	}
	defer rows.Close()
	return scanOutboxRows(rows)
}

func (o *PostgresTypedOutbox) MarkProcessed(ctx context.Context, eventID string, now time.Time) error {
	return o.base.MarkProcessed(ctx, eventID, now)
}

func (o *PostgresTypedOutbox) MarkFailed(ctx context.Context, eventID string, message string, retryAt time.Time, maxAttempts int) error {
	return o.base.MarkFailed(ctx, eventID, message, retryAt, maxAttempts)
}
