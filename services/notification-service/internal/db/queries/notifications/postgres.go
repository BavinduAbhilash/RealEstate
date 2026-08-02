package notificationdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type PostgresNotificationRepository struct {
	db *sql.DB
}

func NewPostgresNotificationRepository(db *sql.DB) *PostgresNotificationRepository {
	return &PostgresNotificationRepository{db: db}
}

func (r *PostgresNotificationRepository) HandleEvent(ctx context.Context, envelope events.Envelope) error {
	input, ok, err := r.inputFromEvent(ctx, envelope)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	_, err = r.CreateNotification(ctx, input)
	return err
}

func (r *PostgresNotificationRepository) CreateNotification(ctx context.Context, input NotificationInput) (*NotificationRecord, error) {
	if input.SourceEventID == "" || input.Channel == "" || input.TemplateKey == "" {
		return nil, fmt.Errorf("source_event_id, channel and template_key are required")
	}
	payload, err := json.Marshal(input.Payload)
	if err != nil {
		return nil, fmt.Errorf("marshal notification payload: %w", err)
	}
	record := &NotificationRecord{}
	var payloadRaw []byte
	var sentAt sql.NullTime
	err = r.db.QueryRowContext(ctx, `
		INSERT INTO notification.outbox (
			id, source_event_id, user_id, channel, template_key, payload, status, attempts, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,'pending',0,now())
		ON CONFLICT (source_event_id) DO UPDATE
		SET source_event_id = notification.outbox.source_event_id
		RETURNING id::text, coalesce(source_event_id::text,''), coalesce(user_id::text,''), channel, template_key,
			payload, status, attempts, coalesce(last_error,''), created_at, sent_at
	`, uuid.NewString(), input.SourceEventID, nullableString(input.UserID), input.Channel, input.TemplateKey, string(payload)).
		Scan(&record.ID, &record.SourceEventID, &record.UserID, &record.Channel, &record.TemplateKey, &payloadRaw,
			&record.Status, &record.Attempts, &record.LastError, &record.CreatedAt, &sentAt)
	if err != nil {
		return nil, fmt.Errorf("insert notification outbox: %w", err)
	}
	if len(payloadRaw) > 0 {
		_ = json.Unmarshal(payloadRaw, &record.Payload)
	}
	if sentAt.Valid {
		record.SentAt = &sentAt.Time
	}
	return record, nil
}

func (r *PostgresNotificationRepository) PendingNotifications(ctx context.Context, limit int) ([]NotificationRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, coalesce(source_event_id::text,''), coalesce(user_id::text,''), channel, template_key,
			payload, status, attempts, coalesce(last_error,''), created_at, sent_at
		FROM notification.outbox
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("select pending notifications: %w", err)
	}
	defer rows.Close()
	records := []NotificationRecord{}
	for rows.Next() {
		record, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *PostgresNotificationRepository) MarkNotificationSent(ctx context.Context, id string, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification.outbox
		SET status = 'sent', sent_at = $2, last_error = NULL
		WHERE id = $1
	`, id, now)
	if err != nil {
		return fmt.Errorf("mark notification sent: %w", err)
	}
	return nil
}

func (r *PostgresNotificationRepository) MarkNotificationFailed(ctx context.Context, id string, message string, maxAttempts int) error {
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification.outbox
		SET attempts = attempts + 1,
			last_error = $2,
			status = CASE WHEN attempts + 1 >= $3 THEN 'failed' ELSE 'pending' END
		WHERE id = $1
	`, id, message, maxAttempts)
	if err != nil {
		return fmt.Errorf("mark notification failed: %w", err)
	}
	return nil
}

func (r *PostgresNotificationRepository) resolveLeadOwner(ctx context.Context, leadID string) (string, error) {
	if leadID == "" {
		return "", sql.ErrNoRows
	}
	var userID string
	err := r.db.QueryRowContext(ctx, `SELECT owner_user_id::text FROM lead.leads WHERE id = $1`, leadID).Scan(&userID)
	return userID, err
}

func (r *PostgresNotificationRepository) resolvePaymentUser(ctx context.Context, orderID string) (string, error) {
	if orderID == "" {
		return "", sql.ErrNoRows
	}
	var userID string
	err := r.db.QueryRowContext(ctx, `SELECT user_id::text FROM payment.payment_orders WHERE id = $1`, orderID).Scan(&userID)
	return userID, err
}

func (r *PostgresNotificationRepository) resolveTourJobOwner(ctx context.Context, jobID string) (string, error) {
	if jobID == "" {
		return "", sql.ErrNoRows
	}
	var userID string
	err := r.db.QueryRowContext(ctx, `SELECT created_by::text FROM tour.tour_jobs WHERE id = $1`, jobID).Scan(&userID)
	return userID, err
}

func (r *PostgresNotificationRepository) resolveListingOwner(ctx context.Context, propertyID string) (string, error) {
	if propertyID == "" {
		return "", sql.ErrNoRows
	}
	var userID string
	err := r.db.QueryRowContext(ctx, `SELECT owner_user_id::text FROM listing.properties WHERE id = $1`, propertyID).Scan(&userID)
	return userID, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotification(scanner rowScanner) (*NotificationRecord, error) {
	var record NotificationRecord
	var payloadRaw []byte
	var sentAt sql.NullTime
	if err := scanner.Scan(&record.ID, &record.SourceEventID, &record.UserID, &record.Channel, &record.TemplateKey, &payloadRaw,
		&record.Status, &record.Attempts, &record.LastError, &record.CreatedAt, &sentAt); err != nil {
		return nil, err
	}
	if len(payloadRaw) > 0 {
		_ = json.Unmarshal(payloadRaw, &record.Payload)
	}
	if sentAt.Valid {
		record.SentAt = &sentAt.Time
	}
	return &record, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
