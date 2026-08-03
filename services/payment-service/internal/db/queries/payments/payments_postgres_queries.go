package paymentdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	paymentlogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresPaymentRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresPaymentRepository(db *sql.DB, outbox EventOutbox) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{db: db, outbox: outbox}
}

func (r *PostgresPaymentRepository) CreateOrder(ctx context.Context, input CreateOrderInput) (*PaymentOrder, error) {
	if err := paymentlogic.ValidatePlatformPaymentPurpose(input.Purpose); err != nil {
		return nil, err
	}
	if input.UserID == "" || input.Amount <= 0 {
		return nil, errors.New("user_id and positive amount are required")
	}
	if input.IdempotencyKey != "" {
		existing, err := r.findOrderByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	if input.ID == "" {
		input.ID = uuid.NewString()
	}
	if input.Currency == "" {
		input.Currency = "LKR"
	}
	if input.Provider == "" {
		input.Provider = "mock"
	}
	metadata, err := json.Marshal(input.Metadata)
	if err != nil {
		return nil, fmt.Errorf("marshal payment metadata: %w", err)
	}
	now := time.Now().UTC()
	order := &PaymentOrder{}
	err = r.db.QueryRowContext(ctx, `
		INSERT INTO payment.payment_orders (
			id, user_id, property_id, purpose, amount, currency, status, provider, provider_order_id, metadata, idempotency_key, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,'payment_pending',$7,$8,$9::jsonb,$10,$11,$11)
		RETURNING id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
	`, input.ID, input.UserID, nullableString(input.PropertyID), input.Purpose, input.Amount, input.Currency,
		input.Provider, "mock_order_"+input.ID, string(metadata), nullableString(input.IdempotencyKey), now).Scan(
		&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert payment order: %w", err)
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.PaymentOrderCreatedV1, "payment-service", map[string]any{
			"payment_order_id": order.ID,
			"purpose":          order.Purpose,
		}))
	}
	return order, nil
}

func (r *PostgresPaymentRepository) RecordWebhookSuccess(ctx context.Context, input WebhookSuccessInput) (*WebhookResult, error) {
	if input.Provider == "" || input.ProviderEventID == "" || input.OrderID == "" {
		return nil, errors.New("provider, provider_event_id and order_id are required")
	}
	rawPayload, err := json.Marshal(input.RawPayload)
	if err != nil {
		return nil, fmt.Errorf("marshal webhook payload: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO payment.payment_webhook_events (
			id, provider, event_type, provider_event_id, raw_payload, signature, processed, created_at
		)
		VALUES ($1,$2,'payment.succeeded',$3,$4::jsonb,$5,false,$6)
		ON CONFLICT (provider, provider_event_id) DO NOTHING
	`, uuid.NewString(), input.Provider, input.ProviderEventID, string(rawPayload), input.Signature, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("insert webhook event: %w", err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		order, err := r.findOrderByID(ctx, input.OrderID)
		if err != nil {
			return nil, err
		}
		return &WebhookResult{Order: *order, Duplicate: true}, nil
	}

	order := PaymentOrder{}
	err = tx.QueryRowContext(ctx, `
		UPDATE payment.payment_orders
		SET status = 'payment_success', updated_at = now()
		WHERE id = $1
		RETURNING id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
	`, input.OrderID).Scan(
		&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("mark order success: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.payment_transactions (
			id, payment_order_id, provider, provider_payment_id, amount, currency, status, raw_provider_response, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,'payment_success',$7::jsonb,$8)
	`, uuid.NewString(), order.ID, input.Provider, input.ProviderPaymentID, order.Amount, order.Currency, string(rawPayload), time.Now().UTC()); err != nil {
		return nil, fmt.Errorf("insert payment transaction: %w", err)
	}
	invoiceID := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.invoices (
			id, user_id, invoice_number, status, total_amount, currency, issued_at, paid_at, created_at, updated_at
		)
		VALUES ($1,$2,$3,'paid',$4,$5,now(),now(),now(),now())
	`, invoiceID, order.UserID, invoiceNumber(order.ID), order.Amount, order.Currency); err != nil {
		return nil, fmt.Errorf("insert invoice: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.invoice_items (id, invoice_id, description, quantity, unit_amount, total_amount, created_at)
		VALUES ($1,$2,$3,1,$4,$4,now())
	`, uuid.NewString(), invoiceID, order.Purpose, order.Amount); err != nil {
		return nil, fmt.Errorf("insert invoice item: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE payment.payment_webhook_events
		SET processed = true, processed_at = now()
		WHERE provider = $1 AND provider_event_id = $2
	`, input.Provider, input.ProviderEventID); err != nil {
		return nil, fmt.Errorf("mark webhook processed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.PaymentSucceededV1, "payment-service", map[string]any{
			"payment_order_id": order.ID,
			"purpose":          order.Purpose,
		}))
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.NotificationRequestedV1, "payment-service", map[string]any{
			"template_key":       events.PaymentSucceededV1,
			"user_id":            order.UserID,
			"payment_order_id":   order.ID,
			"payment_purpose":    order.Purpose,
			"payment_currency":   order.Currency,
			"payment_amount_lkr": order.Amount,
		}))
	}
	return &WebhookResult{Order: order}, nil
}

func (r *PostgresPaymentRepository) RecordWebhookFailure(ctx context.Context, input WebhookFailureInput) (*WebhookResult, error) {
	if input.Provider == "" || input.ProviderEventID == "" || input.OrderID == "" {
		return nil, errors.New("provider, provider_event_id and order_id are required")
	}
	rawPayload, err := json.Marshal(input.RawPayload)
	if err != nil {
		return nil, fmt.Errorf("marshal webhook payload: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO payment.payment_webhook_events (
			id, provider, event_type, provider_event_id, raw_payload, signature, processed, created_at
		)
		VALUES ($1,$2,'payment.failed',$3,$4::jsonb,$5,false,$6)
		ON CONFLICT (provider, provider_event_id) DO NOTHING
	`, uuid.NewString(), input.Provider, input.ProviderEventID, string(rawPayload), input.Signature, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("insert webhook event: %w", err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		order, err := r.findOrderByID(ctx, input.OrderID)
		if err != nil {
			return nil, err
		}
		return &WebhookResult{Order: *order, Duplicate: true}, nil
	}

	order := PaymentOrder{}
	err = tx.QueryRowContext(ctx, `
		UPDATE payment.payment_orders
		SET status = 'payment_failed',
			metadata = coalesce(metadata, '{}'::jsonb) || jsonb_build_object('failure_reason', $2::text),
			updated_at = now()
		WHERE id = $1
		RETURNING id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
	`, input.OrderID, input.FailureReason).Scan(
		&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("mark order failed: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.payment_transactions (
			id, payment_order_id, provider, provider_payment_id, amount, currency, status, raw_provider_response, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,'payment_failed',$7::jsonb,$8)
	`, uuid.NewString(), order.ID, input.Provider, input.ProviderPaymentID, order.Amount, order.Currency, string(rawPayload), time.Now().UTC()); err != nil {
		return nil, fmt.Errorf("insert payment transaction: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE payment.payment_webhook_events
		SET processed = true, processed_at = now()
		WHERE provider = $1 AND provider_event_id = $2
	`, input.Provider, input.ProviderEventID); err != nil {
		return nil, fmt.Errorf("mark webhook processed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.PaymentFailedV1, "payment-service", map[string]any{
			"payment_order_id": order.ID,
			"purpose":          order.Purpose,
			"failure_reason":   input.FailureReason,
		}))
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.NotificationRequestedV1, "payment-service", map[string]any{
			"template_key":       events.PaymentFailedV1,
			"user_id":            order.UserID,
			"payment_order_id":   order.ID,
			"payment_purpose":    order.Purpose,
			"payment_currency":   order.Currency,
			"payment_amount_lkr": order.Amount,
			"failure_reason":     input.FailureReason,
		}))
	}
	return &WebhookResult{Order: order}, nil
}

func (r *PostgresPaymentRepository) findOrderByIdempotencyKey(ctx context.Context, key string) (*PaymentOrder, error) {
	order := &PaymentOrder{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
		FROM payment.payment_orders
		WHERE idempotency_key = $1
	`, key).Scan(&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt)
	return order, err
}

func (r *PostgresPaymentRepository) findOrderByID(ctx context.Context, id string) (*PaymentOrder, error) {
	order := &PaymentOrder{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
		FROM payment.payment_orders
		WHERE id = $1
	`, id).Scan(&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt)
	return order, err
}

func (r *PostgresPaymentRepository) GetUserOrder(ctx context.Context, userID string, orderID string) (*PaymentOrder, error) {
	order := &PaymentOrder{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, coalesce(property_id::text,''), purpose, amount::float8, currency, status, provider, coalesce(provider_order_id,''), created_at, updated_at
		FROM payment.payment_orders
		WHERE id = $1 AND user_id = $2
	`, orderID, userID).Scan(&order.ID, &order.UserID, &order.PropertyID, &order.Purpose, &order.Amount, &order.Currency,
		&order.Status, &order.Provider, &order.ProviderOrderID, &order.CreatedAt, &order.UpdatedAt)
	return order, err
}

func (r *PostgresPaymentRepository) ListUserInvoices(ctx context.Context, userID string) ([]Invoice, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, invoice_number, status, total_amount::float8, currency, issued_at, paid_at, created_at, updated_at
		FROM payment.invoices
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	invoices := []Invoice{}
	for rows.Next() {
		var invoice Invoice
		if err := rows.Scan(&invoice.ID, &invoice.UserID, &invoice.InvoiceNumber, &invoice.Status, &invoice.TotalAmount,
			&invoice.Currency, &invoice.IssuedAt, &invoice.PaidAt, &invoice.CreatedAt, &invoice.UpdatedAt); err != nil {
			return nil, err
		}
		invoices = append(invoices, invoice)
	}
	return invoices, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func invoiceNumber(orderID string) string {
	if len(orderID) > 8 {
		return "INV-" + orderID[:8]
	}
	return "INV-" + orderID
}
