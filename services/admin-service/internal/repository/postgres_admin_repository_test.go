package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cryptogate/realestate/packages/go-common/events"
)

type recordingAdminOutbox struct {
	envelopes []events.Envelope
}

func (o *recordingAdminOutbox) Add(ctx context.Context, envelope events.Envelope) error {
	o.envelopes = append(o.envelopes, envelope)
	return nil
}

func TestReviewListingApprovesAndWritesAuditAndEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("UPDATE listing.properties p")).
		WithArgs("listing-1", "approved").
		WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id", "slug", "title", "description", "property_type", "sale_or_rent", "status", "price_lkr", "ai_tour_available", "created_at", "updated_at", "published_at"}).
			AddRow("listing-1", "owner-1", "home", "Home", "", "house", "sale", "approved", "10000000", false, now, now, nil))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admin.admin_reviews")).
		WithArgs(sqlmock.AnyArg(), "property", "listing-1", "approved", "admin-1", nil).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admin.audit_logs")).
		WithArgs(sqlmock.AnyArg(), "admin-1", "listing.approve", "property", "listing-1", nil, nil, "{}").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	outbox := &recordingAdminOutbox{}
	repo := NewPostgresAdminRepository(db, outbox)
	listing, err := repo.ReviewListing(context.Background(), ReviewInput{
		Actor:    ActorContext{AdminUserID: "admin-1"},
		EntityID: "listing-1",
		Approved: true,
	})
	if err != nil {
		t.Fatalf("review listing: %v", err)
	}
	if listing.Status != "approved" {
		t.Fatalf("listing status = %q", listing.Status)
	}
	if len(outbox.envelopes) != 2 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if outbox.envelopes[0].EventType != events.NotificationRequestedV1 || outbox.envelopes[1].EventType != events.AdminReviewCompletedV1 {
		t.Fatalf("outbox event types = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestRefundPaymentDefaultsToOrderAmountAndAudits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT o.id::text")).
		WithArgs("order-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "property_id", "purpose", "amount", "currency", "status", "provider", "provider_order_id", "created_at", "updated_at"}).
			AddRow("order-1", "owner-1", "property-1", "ai_tour", "25000", "LKR", "payment_success", "mock", "mock_order_1", now, now))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payment.refunds")).
		WithArgs(sqlmock.AnyArg(), "order-1", 25000.0, "LKR", "quality issue", "admin-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE payment.payment_orders")).
		WithArgs("order-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO admin.audit_logs")).
		WithArgs(sqlmock.AnyArg(), "admin-1", "payment.refund", "payment_order", "order-1", nil, nil, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewPostgresAdminRepository(db, nil)
	refund, err := repo.RefundPayment(context.Background(), RefundInput{
		Actor:          ActorContext{AdminUserID: "admin-1"},
		PaymentOrderID: "order-1",
		Reason:         "quality issue",
	})
	if err != nil {
		t.Fatalf("refund payment: %v", err)
	}
	if refund.Amount != 25000 || refund.Status != "refunded" {
		t.Fatalf("refund = %#v", refund)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
