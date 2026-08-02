package analyticsdb

import (
	"context"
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

func TestRecordEventStoresRawEventAndAggregatesDailyStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO analytics.events")).
		WithArgs(sqlmock.AnyArg(), "property-1", nil, nil, "visitor-1", "listing_view", "{}", "", "test-agent", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "property_id", "tour_id", "user_id", "anonymous_id", "event_type", "created_at"}).
			AddRow("event-1", "property-1", "", "", "visitor-1", "listing_view", now))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO analytics.daily_property_stats")).
		WithArgs("property-1", sqlmock.AnyArg(), 1, 0, 0, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	outbox := &recordingOutbox{}
	repo := NewPostgresAnalyticsRepository(db, outbox)
	event, err := repo.RecordEvent(context.Background(), EventInput{
		PropertyID:  "property-1",
		AnonymousID: "visitor-1",
		EventType:   "listing_view",
		UserAgent:   "test-agent",
	})
	if err != nil {
		t.Fatalf("record event: %v", err)
	}
	if event.ID != "event-1" {
		t.Fatalf("event id = %q", event.ID)
	}
	if len(outbox.envelopes) != 1 || outbox.envelopes[0].EventType != events.AnalyticsEventRecordedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
