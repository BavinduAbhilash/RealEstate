# Architecture

This platform is a Go microservice system with a Next.js frontend, Firebase identity/storage, service-owned PostgreSQL databases, and event-driven background processing.

## Principles

- Keep services small but meaningful.
- Keep PostgreSQL as the system of record.
- Use one database per service, with UUID references across service boundaries.
- Avoid cross-service writes and cross-database foreign keys.
- Use Firebase Auth for identity and Firebase Storage/GCS for files.
- Use Firestore only for realtime UX projections.
- Use versioned events for long-running workflows.
- Keep local development runnable with mock providers.

## Service Groups

Core request path:

- `api-gateway-service`: public REST entrypoint, Firebase ID token verification, routing, rate limiting, request logging.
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
- Cloud SQL PostgreSQL with one logical database per service, or separate instances for stricter isolation.
- Pub/Sub for versioned domain events.
- Firebase Auth.
- Firebase Storage/GCS for uploads and generated tour assets.
- Firestore for realtime projections.
- Secret Manager for credentials.
- Cloud Logging/Monitoring with JSON logs and request/job correlation IDs.

## Local Direction

Local development uses:

- Docker Compose.
- One Postgres container with separate service databases.
- NATS as a Pub/Sub substitute.
- MinIO as a storage substitute.
- Firebase Emulator Suite when available.
- Mock AI, reconstruction and payment providers.

