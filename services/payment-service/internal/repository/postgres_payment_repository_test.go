package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cryptogate/realestate/packages/go-common/events"
)

type recordingOutbox struct {
	envelopes []events.Envelope
}

func (o *recordingOutbox) Add(ctx context.Context, envelope events.Envelope) error {
	o.envelopes = append(o.envelopes, envelope)
	return nil
}

func TestCreateOrderUsesIdempotencyKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, user_id")).
		WithArgs("idem-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "property_id", "purpose", "amount", "currency", "status", "provider", "provider_order_id", "created_at", "updated_at"}).
			AddRow("order-1", "user-1", "property-1", "ai_tour", 25000.0, "LKR", "payment_pending", "mock", "mock_order_order-1", now, now))

	repo := NewPostgresPaymentRepository(db, nil)
	order, err := repo.CreateOrder(context.Background(), CreateOrderInput{
		UserID:         "user-1",
		PropertyID:     "property-1",
		Purpose:        "ai_tour",
		Amount:         25000,
		IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatalf("create idempotent order: %v", err)
	}
	if order.ID != "order-1" {
		t.Fatalf("order id = %q", order.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestRecordWebhookSuccessCreatesPaymentRecordsAndEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.payment_webhook_events")).
		WithArgs(sqlmock.AnyArg(), "mock", "evt-1", "{}", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("UPDATE payment.payment_orders")).
		WithArgs("order-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "property_id", "purpose", "amount", "currency", "status", "provider", "provider_order_id", "created_at", "updated_at"}).
			AddRow("order-1", "user-1", "property-1", "ai_tour", 25000.0, "LKR", "payment_success", "mock", "mock_order_order-1", now, now))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.payment_transactions")).
		WithArgs(sqlmock.AnyArg(), "order-1", "mock", "pay-1", 25000.0, "LKR", "{}", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.invoices")).
		WithArgs(sqlmock.AnyArg(), "user-1", "INV-order-1", 25000.0, "LKR").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.invoice_items")).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "ai_tour", 25000.0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE payment.payment_webhook_events")).
		WithArgs("mock", "evt-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	outbox := &recordingOutbox{}
	repo := NewPostgresPaymentRepository(db, outbox)
	result, err := repo.RecordWebhookSuccess(context.Background(), WebhookSuccessInput{
		Provider:          "mock",
		ProviderEventID:   "evt-1",
		ProviderPaymentID: "pay-1",
		OrderID:           "order-1",
		RawPayload:        map[string]any{},
	})
	if err != nil {
		t.Fatalf("record webhook success: %v", err)
	}
	if result.Duplicate || result.Order.Status != "payment_success" {
		t.Fatalf("unexpected webhook result: %#v", result)
	}
	if len(outbox.envelopes) != 2 || outbox.envelopes[0].EventType != events.PaymentSucceededV1 || outbox.envelopes[1].EventType != events.NotificationRequestedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestRecordWebhookFailureCreatesPaymentFailedEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.payment_webhook_events")).
		WithArgs(sqlmock.AnyArg(), "mock", "evt-fail-1", "{}", "", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("UPDATE payment.payment_orders")).
		WithArgs("order-1", "card declined").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "property_id", "purpose", "amount", "currency", "status", "provider", "provider_order_id", "created_at", "updated_at"}).
			AddRow("order-1", "user-1", "property-1", "ai_tour", 25000.0, "LKR", "payment_failed", "mock", "mock_order_order-1", now, now))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.payment_transactions")).
		WithArgs(sqlmock.AnyArg(), "order-1", "mock", "pay-1", 25000.0, "LKR", "{}", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE payment.payment_webhook_events")).
		WithArgs("mock", "evt-fail-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	outbox := &recordingOutbox{}
	repo := NewPostgresPaymentRepository(db, outbox)
	result, err := repo.RecordWebhookFailure(context.Background(), WebhookFailureInput{
		Provider:          "mock",
		ProviderEventID:   "evt-fail-1",
		ProviderPaymentID: "pay-1",
		OrderID:           "order-1",
		FailureReason:     "card declined",
		RawPayload:        map[string]any{},
	})
	if err != nil {
		t.Fatalf("record webhook failure: %v", err)
	}
	if result.Duplicate || result.Order.Status != "payment_failed" {
		t.Fatalf("unexpected webhook result: %#v", result)
	}
	if len(outbox.envelopes) != 2 || outbox.envelopes[0].EventType != events.PaymentFailedV1 || outbox.envelopes[1].EventType != events.NotificationRequestedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

var _ = sql.ErrNoRows
