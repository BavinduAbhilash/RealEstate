package notificationdb

import (
	"context"
	"database/sql"

	"github.com/cryptogate/realestate/packages/go-common/events"
)

func (r *PostgresNotificationRepository) inputFromEvent(ctx context.Context, envelope events.Envelope) (NotificationInput, bool, error) {
	input := NotificationInput{
		SourceEventID: envelope.EventID,
		Channel:       defaultString(stringFromPayload(envelope.Payload, "channel"), "email"),
		TemplateKey:   envelope.EventType,
		Payload:       envelope.Payload,
	}

	switch envelope.EventType {
	case events.NotificationRequestedV1:
		input.TemplateKey = defaultString(stringFromPayload(envelope.Payload, "template_key"), events.NotificationRequestedV1)
		input.UserID = stringFromPayload(envelope.Payload, "user_id")
	case events.LeadCreatedV1:
		input.TemplateKey = events.LeadCreatedV1
		input.UserID = firstNonEmpty(stringFromPayload(envelope.Payload, "owner_id"), stringFromPayload(envelope.Payload, "owner_user_id"))
		if input.UserID == "" {
			userID, err := r.resolveLeadOwner(ctx, stringFromPayload(envelope.Payload, "lead_id"))
			if err != nil && err != sql.ErrNoRows {
				return NotificationInput{}, false, err
			}
			input.UserID = userID
		}
	case events.PaymentSucceededV1, events.PaymentFailedV1:
		input.TemplateKey = envelope.EventType
		input.UserID = stringFromPayload(envelope.Payload, "user_id")
		if input.UserID == "" {
			userID, err := r.resolvePaymentUser(ctx, stringFromPayload(envelope.Payload, "payment_order_id"))
			if err != nil && err != sql.ErrNoRows {
				return NotificationInput{}, false, err
			}
			input.UserID = userID
		}
	case events.TourReadyForReviewV1:
		input.TemplateKey = events.TourReadyForReviewV1
		input.UserID = stringFromPayload(envelope.Payload, "user_id")
		if input.UserID == "" {
			userID, err := r.resolveTourJobOwner(ctx, stringFromPayload(envelope.Payload, "tour_job_id"))
			if err != nil && err != sql.ErrNoRows {
				return NotificationInput{}, false, err
			}
			input.UserID = userID
		}
	case events.ListingPublishedV1:
		input.TemplateKey = events.ListingPublishedV1
		input.UserID = stringFromPayload(envelope.Payload, "user_id")
		if input.UserID == "" {
			userID, err := r.resolveListingOwner(ctx, stringFromPayload(envelope.Payload, "property_id"))
			if err != nil && err != sql.ErrNoRows {
				return NotificationInput{}, false, err
			}
			input.UserID = userID
		}
	case "listing.approved.v1", "listing.rejected.v1", "verification.approved.v1", "verification.rejected.v1":
		input.TemplateKey = envelope.EventType
		input.UserID = stringFromPayload(envelope.Payload, "user_id")
	default:
		return NotificationInput{}, false, nil
	}
	return input, true, nil
}

func stringFromPayload(payload map[string]any, key string) string {
	value, ok := payload[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
