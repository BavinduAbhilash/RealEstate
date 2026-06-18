package repository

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

func TestCreateTourJobValidatesOwnerPrivateVideoAndPublishesQualityEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS")).
		WithArgs("property-1", "owner-1", "video-1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO tour.tour_jobs")).
		WithArgs(sqlmock.AnyArg(), "property-1", "video-1", "owner-1", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "property_id", "video_media_asset_id", "status", "quality_score", "failure_reason", "payment_order_id", "created_by", "created_at", "updated_at", "started_at", "completed_at",
		}).AddRow("job-1", "property-1", "video-1", "pending", 0, "", "", "owner-1", now, now, nil, nil))
	mock.ExpectCommit()

	outbox := &recordingOutbox{}
	repo := NewPostgresTourJobRepository(db, outbox)
	job, err := repo.CreateTourJob(context.Background(), CreateTourJobInput{
		PropertyID:        "property-1",
		OwnerUserID:       "owner-1",
		VideoMediaAssetID: "video-1",
	})
	if err != nil {
		t.Fatalf("create tour job: %v", err)
	}
	if job.Status != "pending" {
		t.Fatalf("status = %q", job.Status)
	}
	if len(outbox.envelopes) != 1 || outbox.envelopes[0].EventType != events.VideoQualityCheckRequestedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}
