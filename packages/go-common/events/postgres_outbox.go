package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type PostgresOutbox struct {
	db *sql.DB
}

func NewPostgresOutbox(db *sql.DB) *PostgresOutbox {
	return &PostgresOutbox{db: db}
}

func (o *PostgresOutbox) Add(ctx context.Context, envelope Envelope) error {
	payload, err := json.Marshal(envelope.Payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	_, err = o.db.ExecContext(ctx, `
		INSERT INTO notification.event_outbox (
			event_id, event_type, producer, payload, status, attempts, occurred_at, available_at
		)
		VALUES ($1, $2, $3, $4::jsonb, $5, 0, $6, $6)
		ON CONFLICT (event_id) DO NOTHING
	`, envelope.EventID, envelope.EventType, envelope.Producer, string(payload), OutboxPending, envelope.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}

func (o *PostgresOutbox) Pending(ctx context.Context, limit int, now time.Time) ([]OutboxRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := o.db.QueryContext(ctx, `
		SELECT event_id, event_type, occurred_at, producer, payload, status, attempts, last_error, available_at, processed_at
		FROM notification.event_outbox
		WHERE status = $1 AND available_at <= $2
		ORDER BY occurred_at ASC
		LIMIT $3
	`, OutboxPending, now, limit)
	if err != nil {
		return nil, fmt.Errorf("select pending outbox events: %w", err)
	}
	defer rows.Close()
	return scanOutboxRows(rows)
}

func scanOutboxRows(rows *sql.Rows) ([]OutboxRecord, error) {
	records := []OutboxRecord{}
	for rows.Next() {
		var record OutboxRecord
		var payload []byte
		var lastError sql.NullString
		var processedAt sql.NullTime
		if err := rows.Scan(
			&record.Envelope.EventID,
			&record.Envelope.EventType,
			&record.Envelope.OccurredAt,
			&record.Envelope.Producer,
			&payload,
			&record.Status,
			&record.Attempts,
			&lastError,
			&record.AvailableAt,
			&processedAt,
		); err != nil {
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		if len(payload) > 0 {
			if err := json.Unmarshal(payload, &record.Envelope.Payload); err != nil {
				return nil, fmt.Errorf("unmarshal outbox payload: %w", err)
			}
		}
		if lastError.Valid {
			record.LastError = lastError.String
		}
		if processedAt.Valid {
			record.ProcessedAt = &processedAt.Time
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate outbox events: %w", err)
	}
	return records, nil
}

func (o *PostgresOutbox) MarkProcessed(ctx context.Context, eventID string, now time.Time) error {
	_, err := o.db.ExecContext(ctx, `
		UPDATE notification.event_outbox
		SET status = $2, processed_at = $3, last_error = NULL
		WHERE event_id = $1
	`, eventID, OutboxProcessed, now)
	if err != nil {
		return fmt.Errorf("mark outbox event processed: %w", err)
	}
	return nil
}

func (o *PostgresOutbox) MarkFailed(ctx context.Context, eventID string, message string, retryAt time.Time, maxAttempts int) error {
	_, err := o.db.ExecContext(ctx, `
		UPDATE notification.event_outbox
		SET attempts = attempts + 1,
			last_error = $2,
			status = CASE WHEN attempts + 1 >= $4 THEN $5 ELSE $6 END,
			available_at = $3
		WHERE event_id = $1
	`, eventID, message, retryAt, maxAttempts, OutboxDeadLetter, OutboxPending)
	if err != nil {
		return fmt.Errorf("mark outbox event failed: %w", err)
	}
	return nil
}
