locals {
  pubsub_topics = [
    "media.video_uploaded.v1",
    "video.quality_check_requested.v1",
    "video.quality_check_passed.v1",
    "video.quality_check_failed.v1",
    "payment.order_created.v1",
    "payment.succeeded.v1",
    "payment.failed.v1",
    "tour.generation_requested.v1",
    "reconstruction.job_created.v1",
    "reconstruction.completed.v1",
    "reconstruction.failed.v1",
    "walking_points.generated.v1",
    "ai_metadata.completed.v1",
    "tour.ready_for_review.v1",
    "listing.published.v1",
    "lead.created.v1",
    "notification.requested.v1",
    "verification.submitted.v1",
    "admin.review_completed.v1",
    "billing.invoice_issued.v1",
    "analytics.event_recorded.v1",
    "document.access_requested.v1"
  ]
}

resource "google_pubsub_topic" "domain_events" {
  for_each = toset(local.pubsub_topics)
  name     = each.value
}

