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

func TestCreateMediaAssetDefaultsVideoToPrivateAndPublishesVideoEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO media.media_assets")).
		WithArgs("asset-1", "owner-1", "property-1", "video", "walkthrough_video", "realestate-private", sqlmock.AnyArg(), nil, "video/mp4", int64(2048), "", "private", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "owner_user_id", "property_id", "media_type", "purpose", "storage_bucket", "storage_path", "public_url", "content_type", "size_bytes", "checksum", "status", "visibility", "created_at", "updated_at",
		}).AddRow("asset-1", "owner-1", "property-1", "video", "walkthrough_video", "realestate-private", "private/owner-1/video.mp4", "", "video/mp4", int64(2048), "", "uploaded", "private", now, now))

	outbox := &recordingOutbox{}
	repo := NewPostgresMediaRepository(db, outbox)
	asset, err := repo.CreateMediaAsset(context.Background(), MediaAssetInput{
		ID:          "asset-1",
		OwnerUserID: "owner-1",
		PropertyID:  "property-1",
		MediaType:   "video",
		Purpose:     "walkthrough_video",
		ContentType: "video/mp4",
		SizeBytes:   2048,
	})
	if err != nil {
		t.Fatalf("create media asset: %v", err)
	}
	if asset.Visibility != "private" || asset.StorageBucket != "realestate-private" {
		t.Fatalf("asset visibility/bucket = %s/%s", asset.Visibility, asset.StorageBucket)
	}
	if len(outbox.envelopes) != 1 || outbox.envelopes[0].EventType != events.MediaVideoUploadedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestValidateMediaTypeRejectsWrongVideoContentType(t *testing.T) {
	if err := validateMediaType("video", "image/jpeg", 100); err == nil {
		t.Fatal("expected video content type validation error")
	}
}
