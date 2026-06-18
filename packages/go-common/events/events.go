package events

import "time"

const (
	MediaVideoUploadedV1         = "media.video_uploaded.v1"
	VideoQualityCheckRequestedV1 = "video.quality_check_requested.v1"
	VideoQualityCheckPassedV1    = "video.quality_check_passed.v1"
	VideoQualityCheckFailedV1    = "video.quality_check_failed.v1"
	PaymentOrderCreatedV1        = "payment.order_created.v1"
	PaymentSucceededV1           = "payment.succeeded.v1"
	PaymentFailedV1              = "payment.failed.v1"
	TourGenerationRequestedV1    = "tour.generation_requested.v1"
	ReconstructionJobCreatedV1   = "reconstruction.job_created.v1"
	ReconstructionCompletedV1    = "reconstruction.completed.v1"
	ReconstructionFailedV1       = "reconstruction.failed.v1"
	WalkingPointsGeneratedV1     = "walking_points.generated.v1"
	AIMetadataCompletedV1        = "ai_metadata.completed.v1"
	TourReadyForReviewV1         = "tour.ready_for_review.v1"
	ListingPublishedV1           = "listing.published.v1"
	LeadCreatedV1                = "lead.created.v1"
	NotificationRequestedV1      = "notification.requested.v1"
	VerificationSubmittedV1      = "verification.submitted.v1"
	AdminReviewCompletedV1       = "admin.review_completed.v1"
	BillingInvoiceIssuedV1       = "billing.invoice_issued.v1"
	AnalyticsEventRecordedV1     = "analytics.event_recorded.v1"
	DocumentAccessRequestedV1    = "document.access_requested.v1"
)

type Envelope struct {
	EventID    string         `json:"event_id"`
	EventType  string         `json:"event_type"`
	OccurredAt time.Time      `json:"occurred_at"`
	Producer   string         `json:"producer"`
	Payload    map[string]any `json:"payload"`
}

func NewEnvelope(eventID string, eventType string, producer string, payload map[string]any) Envelope {
	return Envelope{
		EventID:    eventID,
		EventType:  eventType,
		OccurredAt: time.Now().UTC(),
		Producer:   producer,
		Payload:    payload,
	}
}
