# Microservices

Each service owns its schema contract, runtime code, and deployment configuration. Internal APIs expose service-owned capabilities instead of allowing direct database access from other services. Physical migration files are centrally ordered at repository root so deployment has one lock, ledger, checksum stream, and rollback sequence.

| Service | Main Responsibility | Owns PostgreSQL DB | Firebase Dependency |
| --- | --- | --- | --- |
| api-gateway-service | Public API, auth verification, routing | No | Firebase Auth |
| user-service | Users, roles, profiles | Yes | Firebase UID reference |
| listing-service | Listings, property data, publishing | Yes | None |
| media-service | Upload metadata and file ownership | Yes | Storage/GCS |
| tour-service | Tour jobs, manifests, published tours | Yes | Firestore tour status, Storage/GCS assets |
| reconstruction-service | 3D provider jobs and asset import | Yes | Storage/GCS assets |
| walking-point-service | Generated walking path graph | Yes | None |
| ai-metadata-service | AI labels, text, translations | Yes | None |
| search-service | Search projection | Yes | None |
| lead-service | Leads and lead messages | Yes | Firestore lead mirror |
| payment-service | Orders, webhooks, transactions, refunds | Yes | None |
| verification-service | Identity/property verification | Yes | Storage/GCS document references |
| notification-service | Delivery records and realtime notifications | Yes | Firestore notifications, FCM |
| admin-service | Reviews and audit logs | Yes | Firestore admin alerts mirror |
| analytics-service | Raw events and daily stats | Yes | None |
| document-service | Private document access and signed URL audit | Yes | Storage/GCS signed URLs |
| billing-service | Plans, subscriptions, credits, invoices | Yes | None |

## Internal Communication

Use REST/gRPC for simple request-response paths:

- Gateway to user/listing/media/tour/payment/lead/verification/admin.
- Service-to-service reads when freshness is required.

Use events for long-running workflows:

- Media upload to tour generation.
- Payment success to tour queueing.
- Reconstruction completion to walking point and AI metadata processing.
- Tour ready for review to notifications and owner dashboard projections.

## Service Database Rule

Only the owning service writes its own database. Other services store UUID references but do not create foreign keys across services. Cross-service consistency is achieved through APIs, events, idempotency keys, retries, and reconciliation jobs.

All schemas are changed through paired files in root `migrations/`. Service folders must not contain migration directories or SQL migration snapshots; architecture tests enforce this separation.
