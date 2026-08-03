package notificationdb

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cryptogate/realestate/packages/go-common/events"
)

func TestHandleEventCreatesLeadNotificationOutboxRecord(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now().UTC()
	eventID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO notification.outbox")).
		WithArgs(sqlmock.AnyArg(), eventID, "11111111-1111-1111-1111-111111111111", "email", events.LeadCreatedV1, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "source_event_id", "user_id", "channel", "template_key", "payload", "status", "attempts", "last_error", "created_at", "sent_at"}).
			AddRow("notification-1", eventID, "11111111-1111-1111-1111-111111111111", "email", events.LeadCreatedV1, []byte(`{"lead_id":"lead-1","owner_id":"11111111-1111-1111-1111-111111111111"}`), "pending", 0, "", now, nil))

	repo := NewPostgresNotificationRepository(db)
	err = repo.HandleEvent(context.Background(), events.Envelope{
		EventID:   eventID,
		EventType: events.LeadCreatedV1,
		Producer:  "lead-service",
		Payload: map[string]any{
			"lead_id":  "lead-1",
			"owner_id": "11111111-1111-1111-1111-111111111111",
		},
	})
	if err != nil {
		t.Fatalf("handle event: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestHandleUnsupportedEventIsNoop(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewPostgresNotificationRepository(db)
	err = repo.HandleEvent(context.Background(), events.Envelope{EventID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", EventType: "unknown.v1"})
	if err != nil {
		t.Fatalf("handle unsupported event: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
