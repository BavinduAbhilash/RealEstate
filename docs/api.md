# REST API Contract

All API Gateway responses use this envelope:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "request_id": "uuid"
}
```

Errors use:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Human readable message",
    "details": {}
  },
  "request_id": "uuid"
}
```

## Auth

Public routes require no auth. Owner routes require `OWNER`. Admin routes require `ADMIN` or `SUPER_ADMIN`.

Local mock tokens:

- `Bearer dev-owner`
- `Bearer dev-owner2`
- `Bearer dev-admin`
- `Bearer dev-super-admin`

## Health

- `GET /health`
- `GET /v1/health`
- `GET /v1/me` owner/admin auth
- `POST /v1/auth/users` service-level mock/Firebase identity upsert

## Public Visitor Routes

- `GET /v1/public/listings`
- `GET /v1/public/search/listings`
- `GET /v1/public/listings/{slug}`
- `GET /v1/public/listings/{id}/trust-score`
- `GET /v1/public/tours/{slug}`
- `GET /v1/public/tours/{slug}/manifest`
- `POST /v1/public/listings/{id}/leads`
- `POST /v1/public/analytics/events`

Public listing responses include approximate/public location fields, public photos, AI tour badge, and trust score. They do not include private addresses, private media paths, payment records, owner dashboards, or admin data.

## Owner Routes

- `POST /v1/owner/listings`
- `GET /v1/owner/listings`
- `GET /v1/owner/listings/{id}`
- `PATCH /v1/owner/listings/{id}`
- `POST /v1/owner/listings/{id}/submit-review`
- `POST /v1/owner/listings/{id}/publish`
- `POST /v1/owner/listings/{id}/unpublish`
- `POST /v1/owner/profile`
- `PATCH /v1/owner/profile`
- `GET /v1/owner/profile`
- `POST /v1/buyer/profile`
- `GET /v1/buyer/profile`
- `POST /v1/owner/media/upload-sessions`
- `POST /v1/owner/media/assets`
- `POST /v1/owner/listings/{id}/media`
- `GET /v1/owner/media/{id}`
- `GET /v1/owner/media/assets/{id}`
- `DELETE /v1/owner/media/{id}`
- `POST /v1/owner/verification/identity`
- `GET /v1/owner/verification/status`
- `POST /v1/owner/listings/{id}/documents`
- `GET /v1/owner/listings/{id}/documents`
- `POST /v1/owner/payments/orders`
- `GET /v1/owner/payments/orders/{id}`
- `POST /v1/owner/payments/orders/{id}/checkout`
- `GET /v1/owner/payments/orders/{id}/status`
- `GET /v1/owner/invoices`
- `POST /v1/owner/listings/{id}/tour-jobs`
- `GET /v1/owner/tour-jobs/{id}`
- `POST /v1/owner/tour-jobs/{id}/cancel`
- `POST /v1/owner/tours/{id}/publish`
- `GET /v1/owner/tours/{id}/nodes`
- `POST /v1/owner/tours/{id}/nodes`
- `PATCH /v1/owner/tours/{id}/nodes/{nodeId}`
- `DELETE /v1/owner/tours/{id}/nodes/{nodeId}`
- `POST /v1/owner/tours/{id}/edges`
- `DELETE /v1/owner/tours/{id}/edges/{edgeId}`
- `GET /v1/owner/leads`
- `GET /v1/owner/leads/{id}`
- `PATCH /v1/owner/leads/{id}/status`
- `GET /v1/owner/listings/{id}/analytics`

## Payment And Tour Lifecycle

- `POST /v1/owner/listings/{id}/tour-jobs` validates owner/listing/video ownership and queues an async mock video quality check.
- The tour quality worker creates an `ai_tour` payment order only after quality passes; failed videos remain in `quality_failed` with feedback.
- `POST /v1/owner/payments/orders/{id}/checkout` creates a mock checkout session but does not mark payment success.
- `POST /v1/webhooks/mock-payment` is the trusted local payment signal. Status `success`/`payment_success` marks success and starts mock reconstruction for AI tour payments; status `failed`/`payment_failed` records a failed transaction and emits `payment.failed.v1`. The handler is idempotent by provider event id.
- The mock pipeline creates reconstruction metadata, tour assets, rooms, nodes, edges, hotspots, AI metadata, a manifest, and a ready-for-review tour.
- Public tour manifests are unavailable until the listing/tour is published.

## Admin Routes

- `GET /v1/admin/listings`
- `GET /v1/admin/listings/{id}`
- `POST /v1/admin/listings/{id}/approve`
- `POST /v1/admin/listings/{id}/reject`
- `GET /v1/admin/verification`
- `POST /v1/admin/verification/{id}/approve`
- `POST /v1/admin/verification/{id}/reject`
- `GET /v1/admin/tour-jobs`
- `GET /v1/admin/tour-jobs/{id}`
- `POST /v1/admin/tour-jobs/{id}/retry`
- `POST /v1/admin/tour-jobs/{id}/cancel`
- `GET /v1/admin/payments`
- `POST /v1/admin/payments/{id}/refund`
- `POST /v1/admin/payments/{id}/credit-owner`
- `GET /v1/admin/analytics/overview`
- `GET /v1/admin/audit-logs`
- `GET /v1/admin/users`
- `POST /v1/admin/users/{id}/roles`
- `POST /v1/admin/users/{id}/suspend`
- `POST /v1/admin/users/{id}/activate`

Admin decisions update entity status and append audit logs.

## Example Requests

Create a public lead:

```json
{
  "name": "Nimal Perera",
  "phone": "+94770000000",
  "email": "nimal@example.com",
  "message": "Can I visit this weekend?",
  "visitor_id": "visitor-123",
  "source": "property_page"
}
```

Create an AI tour payment order directly:

```json
{
  "property_id": "uuid",
  "purpose": "ai_tour",
  "currency": "LKR"
}
```

Mock payment webhook:

```json
{
  "provider_event_id": "evt-local-1",
  "provider_payment_id": "pay-local-1",
  "order_id": "uuid",
  "status": "success"
}
```

Mock failed payment webhook:

```json
{
  "provider_event_id": "evt-local-failed-1",
  "provider_payment_id": "pay-local-failed-1",
  "order_id": "uuid",
  "status": "payment_failed",
  "failure_reason": "card declined"
}
```
