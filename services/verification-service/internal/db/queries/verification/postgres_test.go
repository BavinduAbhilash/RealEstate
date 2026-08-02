package verificationdb

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cryptogate/realestate/packages/go-common/events"
)

type recordingVerificationOutbox struct {
	envelopes []events.Envelope
}

func (o *recordingVerificationOutbox) Add(ctx context.Context, envelope events.Envelope) error {
	o.envelopes = append(o.envelopes, envelope)
	return nil
}

func TestSubmitIdentityCreatesPendingVerificationAndEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now().UTC()
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO verification.owner_verifications")).
		WithArgs(sqlmock.AnyArg(), "user-1", "nic", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "status", "verification_type", "submitted_at", "reviewed_by", "reviewed_at", "rejection_reason", "created_at", "updated_at"}).
			AddRow("verification-1", "user-1", "pending", "nic", now, "", nil, "", now, now))

	outbox := &recordingVerificationOutbox{}
	repo := NewPostgresVerificationRepository(db, outbox)
	item, err := repo.SubmitIdentity(context.Background(), IdentityVerificationInput{UserID: "user-1", VerificationType: "nic"})
	if err != nil {
		t.Fatalf("submit identity: %v", err)
	}
	if item.ID != "verification-1" || item.Status != "pending" {
		t.Fatalf("verification = %#v", item)
	}
	if len(outbox.envelopes) != 1 || outbox.envelopes[0].EventType != events.VerificationSubmittedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestAdminReviewApprovesPropertyDocumentAndUpdatesTrustScore(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE verification.owner_verifications")).
		WithArgs("document-1", "approved", "admin-1", nil).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(regexp.QuoteMeta("UPDATE verification.property_documents")).
		WithArgs("document-1", "approved", "admin-1", nil).
		WillReturnRows(sqlmock.NewRows([]string{"property_id"}).AddRow("property-1"))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE verification.property_trust_scores")).
		WithArgs("property-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	outbox := &recordingVerificationOutbox{}
	repo := NewPostgresVerificationRepository(db, outbox)
	if err := repo.AdminReview(context.Background(), "admin-1", "document-1", true, ""); err != nil {
		t.Fatalf("admin review: %v", err)
	}
	if len(outbox.envelopes) != 1 || outbox.envelopes[0].EventType != events.NotificationRequestedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
