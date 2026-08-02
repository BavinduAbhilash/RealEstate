# Architecture

This platform is a Go microservice system with a Next.js frontend, Firebase identity/storage, schema-owned PostgreSQL domains, and event-driven background processing.

## Principles

- Keep services small but meaningful.
- Keep PostgreSQL as the system of record.
- Use one schema per service in the current shared database, with UUID references and an incremental path to database-per-service isolation.
- Avoid cross-service writes and cross-database foreign keys.
- Use Firebase Auth for identity and Firebase Storage/GCS for files.
- Use Firestore only for realtime UX projections.
- Use versioned events for long-running workflows.
- Keep local development runnable with mock providers.
- Declare every external route once with ownership, auth, traffic, timeout, body, cache, and idempotency policy.
- Bound every resource: HTTP time, headers, bodies, pages, concurrency, database pools, queues, retries, and provider spend.
- Treat capacity as a tested SLO envelope, not an unlimited autoscaling promise.

## Service Groups

Core request path:

- `api-gateway`: the only public REST entrypoint; owns the route catalog, Firebase ID token verification, quotas, concurrency shedding, request policy, and body-free request audit schema.
- `user-service`: profiles and roles linked to Firebase UID.
- `listing-service`: property listing lifecycle and location privacy.
- `media-service`: upload sessions, storage paths, media validation and metadata.
- `tour-service`: tour job lifecycle, tour manifest, published buyer-facing tour data.

Async tour pipeline:

- `reconstruction-service`: provider abstraction for video-to-3D/Gaussian Splat jobs.
- `walking-point-service`: navigation graph generation and editable walking points.
- `ai-metadata-service`: descriptions, translations, room labels and hotspot suggestions.

Business services:

- `search-service`: published listing search index.
- `lead-service`: buyer inquiries and realtime lead status mirror.
- `payment-service`: checkout, webhook verification, transactions and refunds.
- `verification-service`: owner/property verification and trust scores.
- `billing-service`: plans, subscriptions, credits and invoices.
- `document-service`: private document access and signed URLs.

Operations:

- `notification-service`: email/SMS/WhatsApp/FCM placeholders and Firestore notification documents.
- `admin-service`: reviews, moderation, refunds administration and audit logs.
- `analytics-service`: raw events and daily aggregates.

## Production Direction

Recommended production deployment:

- Cloud Run or Kubernetes for Go services.
- Cloud SQL PostgreSQL with schema-per-domain initially; extract a service to its own database or instance only after replacing its cross-schema queries with contracts/events.
- Pub/Sub for versioned domain events.
- Firebase Auth.
- Firebase Storage/GCS for uploads and generated tour assets.
- Firestore for realtime projections.
- Secret Manager for credentials.
- Cloud Logging/Monitoring with JSON logs and request/job correlation IDs.

The maximum design envelope and required CDN/WAF, distributed cache/quota store, connection pooler, autoscaling, load tests, and failure gates are specified in [api-traffic-blueprint.md](api-traffic-blueprint.md). The current in-process gateway limiter is the local/fail-safe layer; global production quotas require an edge and distributed backend.

## External Request Flow

1. CDN/WAF applies TLS, bot, source, request-size, and coarse quota policy.
2. The gateway rejects unknown routes and applies the cataloged deadline/body/concurrency policy.
3. The gateway authenticates the declared auth mode and applies subject/source quota policy.
4. The named API task validates its DTO and calls an owning logic use case; logic enforces object-level authorization and uses a database port for the durable state change.
5. Long work commits an outbox command and returns without executing AI, reconstruction, notification, or analytics aggregation inline.
6. Responses carry a stable request ID; telemetry records the route template/name rather than high-cardinality raw paths.

## Local Direction

Local development uses:

- Docker Compose.
- One Postgres container and one canonical migration stream with service-owned schemas.
- NATS as a Pub/Sub substitute.
- MinIO as a storage substitute.
- Firebase Emulator Suite when available.
- Mock AI, reconstruction and payment providers.
