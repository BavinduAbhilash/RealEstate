# Event Catalog

All domain events are versioned and use the shared event envelope:

```json
{
  "event_id": "uuid",
  "event_type": "payment.succeeded.v1",
  "occurred_at": "2026-06-17T00:00:00Z",
  "producer": "payment-service",
  "payload": {}
}
```

Events are written after database work to the local outbox shape in `notification.event_outbox`. Local development uses typed PostgreSQL outbox consumers plus a NATS transport placeholder; production can swap the transport for Pub/Sub or another broker without changing domain payloads.

The shared Go implementation lives in `packages/go-common/events`:

- `Envelope` standardizes event payloads.
- `MemoryOutbox` is the local/test outbox implementation.
- `PostgresOutbox` writes and reads the shared local event table.
- `PostgresTypedOutbox` lets a worker consume only the event types it owns, avoiding cross-worker event stealing.
- `Dispatcher` runs registered handlers idempotently, retries failures, and moves exhausted events to `dead_letter`.

Notification delivery is intentionally driven by `notification.requested.v1`. Domain services may emit their canonical domain event, then emit a companion notification request with `template_key`, `user_id`, and any rendering payload. This keeps core workflow consumers, such as reconstruction, from competing with notification delivery for the same event row.

| Event | Owner | Purpose |
| --- | --- | --- |
| `media.video_uploaded.v1` | media-service | Raw walkthrough video completed. |
| `video.quality_check_requested.v1` | tour-service | Quality check requested for a tour job. |
| `video.quality_check_passed.v1` | tour-service | Video accepted for AI tour payment. |
| `video.quality_check_failed.v1` | tour-service | Video rejected with retake reason. |
| `payment.order_created.v1` | payment-service | Payment order was created. |
| `payment.succeeded.v1` | payment-service | Provider webhook verified a successful payment. |
| `payment.failed.v1` | payment-service | Provider webhook or status check failed payment. |
| `tour.generation_requested.v1` | tour-service | Tour generation should begin. |
| `reconstruction.job_created.v1` | reconstruction-service | External provider job started. |
| `reconstruction.completed.v1` | reconstruction-service | Generated 3D assets imported. |
| `reconstruction.failed.v1` | reconstruction-service | Provider job failed. |
| `walking_points.generated.v1` | walking-point-service | Navigation graph generated. |
| `ai_metadata.completed.v1` | ai-metadata-service | Labels/descriptions/translations/hotspots completed. |
| `tour.ready_for_review.v1` | ai-metadata-service | Tour manifest and AI metadata are ready for owner/admin preview. |
| `listing.published.v1` | listing-service | Listing became buyer-visible. |
| `lead.created.v1` | lead-service | Buyer inquiry created. |
| `notification.requested.v1` | any service | Notification requested. |
| `verification.submitted.v1` | verification-service | Owner/property verification submitted. |
| `admin.review_completed.v1` | admin-service | Review decision completed. |
| `billing.invoice_issued.v1` | billing-service | Invoice issued for a platform service. |
| `analytics.event_recorded.v1` | analytics-service | Analytics event stored. |
| `document.access_requested.v1` | document-service | Private document access requested. |

Production transport is Google Pub/Sub. Local development uses NATS.
