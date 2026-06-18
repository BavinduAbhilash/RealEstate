# Firebase vs PostgreSQL Service Map

The platform uses PostgreSQL as the source of truth and Firebase for identity, realtime projections, and object storage. Each Go service owns its own PostgreSQL database in production. Local development uses one Postgres server with separate databases.

| Service | PostgreSQL Ownership | Firebase Usage | Decision |
| --- | --- | --- | --- |
| api-gateway-service | None by default. It can add a small rate-limit/audit store later if needed. | Verifies Firebase ID tokens with Firebase Admin SDK. | Firebase Auth belongs here. Gateway forwards trusted identity context to services. |
| user-service | User profiles, role mapping, owner/buyer profile data, status. | Stores Firebase UID reference. Reads token claims mirrored by gateway. | PostgreSQL owns user business profile. Firebase Auth owns login credentials. |
| listing-service | Listings, translations, location privacy, features, saved properties. | None as source of truth. May trigger Firestore owner dashboard projection through events. | PostgreSQL only for listing truth. |
| media-service | Media metadata, upload sessions, validations, ownership and visibility. | Firebase Storage/GCS for photos, videos, documents, generated assets. | PostgreSQL owns file records; Storage owns bytes. |
| tour-service | Tours, tour jobs, manifest references, nodes, rooms, hotspots, assets. | Firestore `/tourStatus/{tourJobId}` projection for live owner progress. Storage/GCS for public tour assets. | PostgreSQL owns tour truth; Firestore mirrors job status. |
| reconstruction-service | Provider jobs and asset imports. | Reads/writes generated assets through Storage/GCS via media/tour workflow. | PostgreSQL owns provider job state. Firebase is storage only. |
| walking-point-service | Generated walking point sets, point graph drafts, export metadata. | None. | PostgreSQL only. The canonical published graph lands in tour-service. |
| ai-metadata-service | AI jobs and generated metadata. | None directly. | PostgreSQL stores AI outputs for audit/review. |
| search-service | Published listing search projection and PostgreSQL full-text index. | None. | PostgreSQL full-text for MVP; adapter can swap later. |
| lead-service | Leads and lead messages. | Firestore `/leadsRealtime/{leadId}` and subcollection messages for owner/buyer live updates. | PostgreSQL owns lead truth; Firestore mirrors conversation/status. |
| payment-service | Payment orders, transactions, webhooks, refunds, seller credits, idempotency. | None for payment truth. | PostgreSQL only. Never trust frontend payment success or Firestore. |
| verification-service | Owner verification, property document verification, trust scores. | Uses Storage/GCS document references created by media/document service. | PostgreSQL owns verification decisions. Storage owns private files. |
| notification-service | Templates, deliveries, delivery attempts. | Firestore `/notifications`, per-user feeds, `/adminAlerts`; FCM placeholder. | PostgreSQL tracks delivery truth; Firestore supports realtime UX. |
| admin-service | Admin reviews and audit logs. | May create/read Firestore `/adminAlerts` projections. | PostgreSQL owns moderation and auditability. |
| analytics-service | Raw analytics events and daily aggregates. | None for MVP. | PostgreSQL owns analytics MVP. Future warehouse can subscribe to events. |
| document-service | Private document access records, grants, signed URL audit. | Firebase Storage/GCS for private documents and signed URLs. | PostgreSQL owns access control decisions; Storage owns bytes. |
| billing-service | Plans, subscriptions, credit packages, invoices and invoice items. | None for billing truth. | PostgreSQL only; payment-service handles settlement. |

Rules:

- Firebase Auth is the identity provider, not the user profile database.
- Firestore is a realtime projection layer, not system-of-record storage.
- Firebase Storage/GCS stores file bytes; PostgreSQL stores ownership, visibility, purpose, audit, and references.
- If Firebase projection data conflicts with PostgreSQL, PostgreSQL wins.
- Services update Firestore only after their PostgreSQL transaction commits and a versioned event is published.

