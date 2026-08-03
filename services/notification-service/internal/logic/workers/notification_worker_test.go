package workers

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cryptogate/realestate/packages/go-common/events"
	notificationdb "github.com/cryptogate/realestate/services/notification-service/internal/db/queries/notifications"
	"github.com/cryptogate/realestate/services/notification-service/internal/logic/notifications"
	"github.com/cryptogate/realestate/services/notification-service/internal/provider"
)

type fakeDeliveryProvider struct {
	sent []provider.Message
}

func (f *fakeDeliveryProvider) SendEmail(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	f.sent = append(f.sent, message)
	return &provider.DeliveryResult{ProviderMessageID: "email-1", Status: "sent"}, nil
}

func (f *fakeDeliveryProvider) SendSMS(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	f.sent = append(f.sent, message)
	return &provider.DeliveryResult{ProviderMessageID: "sms-1", Status: "sent"}, nil
}

func (f *fakeDeliveryProvider) SendWhatsApp(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	f.sent = append(f.sent, message)
	return &provider.DeliveryResult{ProviderMessageID: "whatsapp-1", Status: "sent"}, nil
}

func (f *fakeDeliveryProvider) SendPush(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	f.sent = append(f.sent, message)
	return &provider.DeliveryResult{ProviderMessageID: "push-1", Status: "sent"}, nil
}

func TestProcessOnceDispatchesEventCreatesNotificationAndMarksSent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	eventID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	now := time.Now().UTC()
	eventOutbox := events.NewMemoryOutbox()
	if err := eventOutbox.Add(context.Background(), events.Envelope{
		EventID:   eventID,
		EventType: events.NotificationRequestedV1,
		Producer:  "verification-service",
		Payload: map[string]any{
			"template_key": "verification.approved.v1",
			"user_id":      "11111111-1111-1111-1111-111111111111",
		},
	}); err != nil {
		t.Fatalf("add event: %v", err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO notification.outbox")).
		WithArgs(sqlmock.AnyArg(), eventID, "11111111-1111-1111-1111-111111111111", "email", "verification.approved.v1", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "source_event_id", "user_id", "channel", "template_key", "payload", "status", "attempts", "last_error", "created_at", "sent_at"}).
			AddRow("notification-1", eventID, "11111111-1111-1111-1111-111111111111", "email", "verification.approved.v1", []byte(`{"template_key":"verification.approved.v1","user_id":"11111111-1111-1111-1111-111111111111"}`), "pending", 0, "", now, nil))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).
		WithArgs(50).
		WillReturnRows(sqlmock.NewRows([]string{"id", "source_event_id", "user_id", "channel", "template_key", "payload", "status", "attempts", "last_error", "created_at", "sent_at"}).
			AddRow("notification-1", eventID, "11111111-1111-1111-1111-111111111111", "email", "verification.approved.v1", []byte(`{"template_key":"verification.approved.v1","user_id":"11111111-1111-1111-1111-111111111111"}`), "pending", 0, "", now, nil))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE notification.outbox")).
		WithArgs("notification-1", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	delivery := &fakeDeliveryProvider{}
	w := New(eventOutbox, notifications.NewNotificationUseCases(notificationdb.NewPostgresNotificationRepository(db)), delivery)
	if err := w.ProcessOnce(context.Background()); err != nil {
		t.Fatalf("process once: %v", err)
	}
	if len(delivery.sent) != 1 || delivery.sent[0].TemplateKey != "verification.approved.v1" {
		t.Fatalf("sent messages = %#v", delivery.sent)
	}
	records := eventOutbox.Snapshot()
	if len(records) != 1 || records[0].Status != events.OutboxProcessed {
		t.Fatalf("event outbox records = %#v", records)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
