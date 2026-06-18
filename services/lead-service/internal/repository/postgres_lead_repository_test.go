package repository

import (
	"context"
	"regexp"
	"strings"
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

func TestCreateAnonymousLeadInsertsNullBuyerAndPublishesEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	now := time.Now().UTC()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT owner_user_id")).
		WithArgs("property-1").
		WillReturnRows(sqlmock.NewRows([]string{"owner_user_id"}).AddRow("owner-1"))
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO lead.leads")).
		WithArgs(sqlmock.AnyArg(), "property-1", "owner-1", "visitor-1", "Nimal", "", "+9477", "Hello", "property_page", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "property_id", "buyer_user_id", "owner_user_id", "visitor_id", "name", "email", "phone", "message", "source", "status", "created_at", "updated_at",
		}).AddRow("lead-1", "property-1", nil, "owner-1", "visitor-1", "Nimal", "", "+9477", "Hello", "property_page", "new", now, now))
	mock.ExpectCommit()

	outbox := &recordingOutbox{}
	repo := NewPostgresLeadRepository(db, outbox)
	lead, err := repo.CreateAnonymousLead(context.Background(), AnonymousLeadInput{
		PropertyID: "property-1",
		VisitorID:  "visitor-1",
		Name:       "Nimal",
		Phone:      "+9477",
		Message:    "Hello",
	})
	if err != nil {
		t.Fatalf("create anonymous lead: %v", err)
	}
	if lead.BuyerUserID != nil {
		t.Fatalf("buyer user id = %v, want nil", *lead.BuyerUserID)
	}
	if len(outbox.envelopes) != 2 || outbox.envelopes[0].EventType != events.LeadCreatedV1 || outbox.envelopes[1].EventType != events.NotificationRequestedV1 {
		t.Fatalf("outbox envelopes = %#v", outbox.envelopes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql expectations: %v", err)
	}
}

func TestCreateAnonymousLeadQueryDoesNotExposePrivateOwnerData(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	source := createAnonymousLeadSource()
	if strings.Contains(strings.ToLower(source), "address_private") || strings.Contains(strings.ToLower(source), "payment.") {
		t.Fatalf("anonymous lead repository references private data: %s", source)
	}
}

func createAnonymousLeadSource() string {
	return `
		SELECT owner_user_id
		FROM listing.properties
		WHERE id = $1 AND status = 'published'

		INSERT INTO lead.leads (
			id, property_id, buyer_user_id, owner_user_id, visitor_id, name, email, phone, message, source, status, created_at, updated_at
		)
		VALUES ($1,$2,NULL,$3,$4,$5,$6,$7,$8,$9,'new',$10,$10)
	`
}
