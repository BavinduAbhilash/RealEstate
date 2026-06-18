# BACKEND_GOALS_CODEX.md

Use this file with Codex. Complete the goals one by one in order. Do not skip goals. After each goal, run tests, update the progress checklist, and stop for review before starting the next goal.

## Project

Build the backend for a Sri Lankan seller-direct real estate platform.

Owners can list properties directly, upload photos, documents, and a normal walkthrough video. The platform handles AI/3D tour creation in the backend. Buyers/visitors can browse listings, view AI walkable tours, and send inquiries without signing up.

The platform charges owners for services such as verified listings, AI walkable tour generation, featured listings, and subscriptions. The platform does **not** process the full property purchase payment in MVP.

## Core business rules

1. Visitors/buyers do **not** need to sign up to:
   - search listings
   - view property details
   - view public AI walkable tours
   - submit an inquiry/contact owner form
   - send analytics events such as property view or tour view

2. Visitors/buyers must **not** access:
   - private owner documents
   - exact property location unless listing rules allow it
   - owner dashboard
   - admin dashboard
   - payment/admin records

3. Owners must sign up/login to:
   - create listings
   - upload videos/photos/documents
   - pay for AI tours or verification
   - manage leads
   - publish/unpublish listings

4. Admins must sign up/login and have admin role to:
   - approve/reject listings
   - approve/reject verification documents
   - review failed tour jobs
   - manage refunds/credits
   - view audit logs

5. No real external APIs are available yet. Use provider abstractions and mock implementations for:
   - Firebase Auth
   - object storage
   - payment gateway
   - 3D reconstruction provider
   - AI metadata provider
   - email/SMS/WhatsApp notifications

6. PostgreSQL is the main source of truth.

7. Firestore/Firebase can be integrated later for realtime projections, but backend must work fully without real Firebase credentials.

8. Use modular microservice-friendly architecture. It is acceptable to run services locally through Docker Compose. Service boundaries must be clear even if some code is shared.

9. Use Go for all backend services.

10. All long-running processes must be asynchronous:
    - video quality checking
    - payment confirmation handling
    - 3D reconstruction
    - walking point generation
    - AI metadata generation
    - notifications

---

# Global technical rules for every goal

- Use Go.
- Use PostgreSQL.
- Use UUID primary keys.
- Use `created_at` and `updated_at` timestamps.
- Use clean folder structure.
- Keep domain logic separate from HTTP handlers.
- Use interfaces for external providers.
- Never hardcode secrets.
- Provide `.env.example` entries when adding configuration.
- Add migrations for database changes.
- Add basic tests where practical.
- Add or update API documentation when adding endpoints.
- Add idempotency for payment webhooks and async jobs.
- Public visitor routes must work without auth.
- Owner/admin routes must require auth and authorization.
- Store private document/video paths as private by default.
- Public listing photos and tour assets become public only after publishing.
- Do not implement full property sale/escrow payment in MVP.

---

# Recommended repository structure

```text
real-estate-backend/
  services/
    api-gateway/
    user-service/
    listing-service/
    media-service/
    payment-service/
    tour-service/
    reconstruction-service/
    walking-point-service/
    ai-metadata-service/
    lead-service/
    verification-service/
    notification-service/
    analytics-service/
    admin-service/
    search-service/

  shared/
    config/
    logger/
    auth/
    errors/
    response/
    pagination/
    events/
    database/
    storage/
    validation/
    idempotency/

  migrations/
    000001_init.up.sql
    000001_init.down.sql

  docs/
    api.md
    database.md
    events.md
    backend-goals-progress.md
    architecture.md

  infra/
    docker-compose.yml
    local/

  scripts/
  Makefile
  README.md
  .env.example
```

---

# Main PostgreSQL schemas

Use schema-per-domain style so services can be separated later:

```text
app_user
listing
media
verification
payment
tour
reconstruction
ai
lead
analytics
admin
notification
```

---

# GOAL 00 — Repository, Docker, and local development foundation

## Objective
Create the backend monorepo foundation with local development setup.

## Implement
- Go workspace or multi-module setup.
- Docker Compose with:
  - PostgreSQL
  - Redis or NATS for local events/queues
  - optional MinIO/local storage mock
- Makefile commands:
  - `make dev`
  - `make test`
  - `make migrate-up`
  - `make migrate-down`
  - `make lint` if available
- Root README.
- `.env.example`.
- Basic health endpoint in `api-gateway`:
  - `GET /health`

## Acceptance criteria
- `docker compose up` starts local dependencies.
- `api-gateway` can start locally.
- `GET /health` returns healthy response.
- README explains how to run the backend locally.

---

# GOAL 01 — Database foundation and initial migrations

## Objective
Create the first PostgreSQL migration with all core schemas and base tables.

## Implement schemas
- `app_user`
- `listing`
- `media`
- `verification`
- `payment`
- `tour`
- `reconstruction`
- `ai`
- `lead`
- `analytics`
- `admin`
- `notification`

## Implement base tables

### app_user.users
- id UUID primary key
- auth_provider TEXT not null default 'mock'
- provider_uid TEXT unique not null
- email TEXT
- phone TEXT
- display_name TEXT
- status TEXT not null default 'active'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### app_user.roles
- id UUID primary key
- code TEXT unique not null
- name TEXT not null
- created_at TIMESTAMPTZ not null

Seed roles:
- OWNER
- BUYER
- ADMIN
- SUPER_ADMIN
- AGENT
- PHOTOGRAPHER
- LEGAL_REVIEWER

### app_user.user_roles
- user_id UUID not null
- role_id UUID not null
- created_at TIMESTAMPTZ not null
- primary key user_id, role_id

### app_user.owner_profiles
- id UUID primary key
- user_id UUID unique not null
- full_name TEXT
- preferred_language TEXT default 'en'
- verification_status TEXT default 'not_started'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### app_user.buyer_profiles
- id UUID primary key
- user_id UUID unique not null
- preferred_locations JSONB default '[]'
- budget_min_lkr NUMERIC
- budget_max_lkr NUMERIC
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### listing.properties
- id UUID primary key
- owner_user_id UUID not null
- slug TEXT unique not null
- title TEXT not null
- description TEXT
- property_type TEXT not null
- sale_or_rent TEXT not null
- status TEXT not null default 'draft'
- price_lkr NUMERIC
- bedrooms INT
- bathrooms INT
- floor_area_sqft NUMERIC
- land_size_perches NUMERIC
- floors INT
- parking_spaces INT
- furnished_status TEXT
- ai_tour_available BOOLEAN default false
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null
- published_at TIMESTAMPTZ

### listing.property_translations
- id UUID primary key
- property_id UUID not null
- language_code TEXT not null
- title TEXT
- description TEXT
- ai_generated BOOLEAN default false
- reviewed_by_owner BOOLEAN default false
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null
- unique property_id, language_code

### listing.property_locations
- id UUID primary key
- property_id UUID unique not null
- country TEXT default 'Sri Lanka'
- province TEXT
- district TEXT
- city TEXT
- area TEXT
- address_private TEXT
- latitude_private NUMERIC
- longitude_private NUMERIC
- latitude_public NUMERIC
- longitude_public NUMERIC
- location_privacy TEXT not null default 'approximate'
- exact_location_reveal_policy TEXT default 'owner_approval'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### listing.property_features
- id UUID primary key
- property_id UUID not null
- feature_key TEXT not null
- feature_value TEXT
- created_at TIMESTAMPTZ not null

### media.media_assets
- id UUID primary key
- owner_user_id UUID not null
- property_id UUID
- media_type TEXT not null
- purpose TEXT not null
- storage_bucket TEXT not null
- storage_path TEXT not null
- public_url TEXT
- content_type TEXT
- size_bytes BIGINT
- checksum TEXT
- status TEXT not null default 'pending'
- visibility TEXT not null default 'private'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### media.upload_sessions
- id UUID primary key
- user_id UUID not null
- property_id UUID
- media_type TEXT not null
- purpose TEXT not null
- storage_path TEXT not null
- upload_status TEXT not null default 'created'
- expires_at TIMESTAMPTZ
- created_at TIMESTAMPTZ not null

### verification.owner_verifications
- id UUID primary key
- user_id UUID not null
- status TEXT not null default 'pending'
- verification_type TEXT not null
- submitted_at TIMESTAMPTZ
- reviewed_by UUID
- reviewed_at TIMESTAMPTZ
- rejection_reason TEXT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### verification.property_documents
- id UUID primary key
- property_id UUID not null
- owner_user_id UUID not null
- document_type TEXT not null
- media_asset_id UUID not null
- status TEXT not null default 'pending'
- reviewed_by UUID
- reviewed_at TIMESTAMPTZ
- rejection_reason TEXT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### verification.property_trust_scores
- id UUID primary key
- property_id UUID unique not null
- phone_verified BOOLEAN default false
- email_verified BOOLEAN default false
- owner_identity_verified BOOLEAN default false
- documents_uploaded BOOLEAN default false
- location_verified BOOLEAN default false
- ai_tour_available BOOLEAN default false
- lawyer_reviewed BOOLEAN default false
- score INT not null default 0
- updated_at TIMESTAMPTZ not null

### payment.payment_orders
- id UUID primary key
- user_id UUID not null
- property_id UUID
- purpose TEXT not null
- amount NUMERIC not null
- currency TEXT not null default 'LKR'
- status TEXT not null default 'payment_pending'
- provider TEXT not null default 'mock'
- provider_order_id TEXT
- metadata JSONB default '{}'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

Payment purpose values:
- verified_listing
- ai_tour
- featured_listing
- subscription
- credit_package
- manual_invoice

Payment status values:
- payment_pending
- payment_processing
- payment_success
- payment_failed
- payment_cancelled
- refund_pending
- refunded
- credit_issued

### payment.payment_transactions
- id UUID primary key
- payment_order_id UUID not null
- provider TEXT not null
- provider_payment_id TEXT
- amount NUMERIC not null
- currency TEXT not null default 'LKR'
- status TEXT not null
- raw_provider_response JSONB default '{}'
- created_at TIMESTAMPTZ not null

### payment.payment_webhook_events
- id UUID primary key
- provider TEXT not null
- event_type TEXT
- provider_event_id TEXT
- raw_payload JSONB not null
- signature TEXT
- processed BOOLEAN default false
- processed_at TIMESTAMPTZ
- created_at TIMESTAMPTZ not null

### payment.invoices
- id UUID primary key
- user_id UUID not null
- invoice_number TEXT unique not null
- status TEXT not null default 'draft'
- total_amount NUMERIC not null
- currency TEXT not null default 'LKR'
- issued_at TIMESTAMPTZ
- paid_at TIMESTAMPTZ
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### payment.invoice_items
- id UUID primary key
- invoice_id UUID not null
- description TEXT not null
- quantity INT not null default 1
- unit_amount NUMERIC not null
- total_amount NUMERIC not null
- created_at TIMESTAMPTZ not null

### payment.refunds
- id UUID primary key
- payment_order_id UUID not null
- amount NUMERIC not null
- currency TEXT not null default 'LKR'
- reason TEXT
- status TEXT not null default 'refund_pending'
- created_by UUID
- created_at TIMESTAMPTZ not null
- processed_at TIMESTAMPTZ

### payment.seller_credits
- id UUID primary key
- user_id UUID not null
- amount NUMERIC not null
- currency TEXT not null default 'LKR'
- reason TEXT
- status TEXT not null default 'active'
- expires_at TIMESTAMPTZ
- created_at TIMESTAMPTZ not null

### tour.tours
- id UUID primary key
- property_id UUID unique not null
- slug TEXT unique not null
- status TEXT not null default 'draft'
- start_node_id UUID
- manifest_storage_path TEXT
- public_asset_base_url TEXT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null
- published_at TIMESTAMPTZ

### tour.tour_jobs
- id UUID primary key
- property_id UUID not null
- video_media_asset_id UUID not null
- status TEXT not null default 'pending'
- quality_score NUMERIC
- failure_reason TEXT
- payment_order_id UUID
- created_by UUID not null
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null
- started_at TIMESTAMPTZ
- completed_at TIMESTAMPTZ

Tour job statuses:
- pending
- video_uploaded
- quality_checking
- quality_failed
- payment_required
- payment_pending
- paid
- queued_for_reconstruction
- reconstructing
- reconstruction_failed
- generating_manifest
- walking_points_generating
- ai_metadata_processing
- ready_for_review
- published
- cancelled

### tour.tour_assets
- id UUID primary key
- tour_id UUID not null
- asset_type TEXT not null
- storage_bucket TEXT not null
- storage_path TEXT not null
- public_url TEXT
- format TEXT
- size_bytes BIGINT
- created_at TIMESTAMPTZ not null

### tour.tour_rooms
- id UUID primary key
- tour_id UUID not null
- name TEXT not null
- room_type TEXT
- sort_order INT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### tour.tour_nodes
- id UUID primary key
- tour_id UUID not null
- room_id UUID
- node_key TEXT not null
- position_x NUMERIC not null
- position_y NUMERIC not null
- position_z NUMERIC not null
- rotation_x NUMERIC default 0
- rotation_y NUMERIC default 0
- rotation_z NUMERIC default 0
- thumbnail_url TEXT
- sort_order INT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### tour.tour_node_edges
- id UUID primary key
- tour_id UUID not null
- from_node_id UUID not null
- to_node_id UUID not null
- edge_type TEXT not null default 'walk'
- created_at TIMESTAMPTZ not null
- unique tour_id, from_node_id, to_node_id

### tour.tour_hotspots
- id UUID primary key
- tour_id UUID not null
- node_id UUID
- label TEXT not null
- description TEXT
- hotspot_type TEXT not null
- position_x NUMERIC
- position_y NUMERIC
- position_z NUMERIC
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### reconstruction.provider_jobs
- id UUID primary key
- tour_job_id UUID not null
- provider_name TEXT not null
- provider_job_id TEXT
- status TEXT not null
- request_payload JSONB default '{}'
- response_payload JSONB default '{}'
- error_message TEXT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### ai.ai_jobs
- id UUID primary key
- property_id UUID
- tour_id UUID
- job_type TEXT not null
- provider_name TEXT not null
- status TEXT not null
- input_payload JSONB default '{}'
- output_payload JSONB default '{}'
- error_message TEXT
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### ai.generated_metadata
- id UUID primary key
- property_id UUID not null
- tour_id UUID
- metadata_type TEXT not null
- language_code TEXT
- content JSONB not null
- reviewed BOOLEAN default false
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### lead.leads
- id UUID primary key
- property_id UUID not null
- buyer_user_id UUID
- owner_user_id UUID not null
- visitor_id TEXT
- name TEXT
- email TEXT
- phone TEXT
- message TEXT
- source TEXT default 'property_page'
- status TEXT not null default 'new'
- created_at TIMESTAMPTZ not null
- updated_at TIMESTAMPTZ not null

### lead.lead_messages
- id UUID primary key
- lead_id UUID not null
- sender_user_id UUID
- message TEXT not null
- created_at TIMESTAMPTZ not null

### analytics.events
- id UUID primary key
- property_id UUID
- tour_id UUID
- user_id UUID
- anonymous_id TEXT
- event_type TEXT not null
- event_payload JSONB default '{}'
- ip_hash TEXT
- user_agent TEXT
- created_at TIMESTAMPTZ not null

### analytics.daily_property_stats
- id UUID primary key
- property_id UUID not null
- date DATE not null
- views INT default 0
- tour_opens INT default 0
- leads INT default 0
- saves INT default 0
- unique_visitors INT default 0
- unique property_id, date

### admin.admin_reviews
- id UUID primary key
- entity_type TEXT not null
- entity_id UUID not null
- status TEXT not null
- reviewed_by UUID
- notes TEXT
- created_at TIMESTAMPTZ not null
- reviewed_at TIMESTAMPTZ

### admin.audit_logs
- id UUID primary key
- actor_user_id UUID
- action TEXT not null
- entity_type TEXT
- entity_id UUID
- ip_address TEXT
- user_agent TEXT
- metadata JSONB default '{}'
- created_at TIMESTAMPTZ not null

### notification.outbox
- id UUID primary key
- user_id UUID
- channel TEXT not null
- template_key TEXT not null
- payload JSONB not null
- status TEXT not null default 'pending'
- attempts INT not null default 0
- last_error TEXT
- created_at TIMESTAMPTZ not null
- sent_at TIMESTAMPTZ

## Acceptance criteria
- All migrations run up and down cleanly.
- Roles are seeded.
- Tables exist in separate schemas.
- Basic indexes are created for common filters:
  - listing status
  - property type
  - district/city/area
  - price_lkr
  - owner_user_id
  - tour job status
  - payment order status
  - lead owner_user_id
  - analytics property_id/date

---

# GOAL 02 — Shared backend libraries

## Objective
Create reusable shared packages for all services.

## Implement
- config loader
- structured logger
- error types
- API response helpers
- pagination helpers
- UUID helper
- auth claims struct
- role constants
- status constants
- event envelope type
- database connection helper
- transaction helper
- idempotency helper
- validation helper

## Acceptance criteria
- Services can import shared packages.
- Common response format is defined:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "request_id": "..."
}
```

- Error response format is defined:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Human readable message",
    "details": {}
  },
  "request_id": "..."
}
```

---

# GOAL 03 — API Gateway with public visitor access and protected owner/admin routes

## Objective
Build the API Gateway route structure and auth middleware.

## Implement
- `api-gateway` service in Go.
- Public routes that do not require login.
- Owner routes that require OWNER role.
- Admin routes that require ADMIN or SUPER_ADMIN role.
- Mock auth middleware for local development.
- Firebase auth adapter placeholder, but do not require real Firebase credentials yet.
- Request ID middleware.
- Logging middleware.
- Basic rate limit placeholder.

## Public visitor routes, no signup required
- `GET /v1/public/listings`
- `GET /v1/public/listings/:slug`
- `GET /v1/public/tours/:slug`
- `POST /v1/public/listings/:id/leads`
- `POST /v1/public/analytics/events`

## Protected owner routes
- `/v1/owner/*`

## Protected admin routes
- `/v1/admin/*`

## Acceptance criteria
- Visitor can call public listing/search/tour/lead routes without auth.
- Owner routes reject unauthenticated requests.
- Admin routes reject non-admin users.
- Mock auth can simulate OWNER and ADMIN users for local testing.

---

# GOAL 04 — User service

## Objective
Implement users, roles, owner profiles, and buyer profiles.

## Implement
- Create user from mock/Firebase auth identity.
- Get current authenticated user.
- Assign roles.
- Owner profile creation/update.
- Buyer profile optional creation/update.
- Admin can suspend/activate user.

## Endpoints through gateway
- `GET /v1/me`
- `POST /v1/owner/profile`
- `GET /v1/owner/profile`
- `PATCH /v1/owner/profile`
- `POST /v1/admin/users/:id/suspend`
- `POST /v1/admin/users/:id/activate`

## Acceptance criteria
- Owners can manage own profile.
- Admin can manage users.
- Visitors do not need user records for public browsing.

---

# GOAL 05 — Listing service core

## Objective
Implement owner listing creation and public listing read/search.

## Implement owner features
- Create listing.
- Update listing.
- Delete draft listing.
- Submit listing for review.
- Publish/unpublish after approval rules.
- Owner can only access/edit own listing.

## Implement public visitor features
- Search published listings without login.
- View published listing details without login.
- Show approximate location publicly.
- Hide exact private address from public response.

## Listing statuses
- draft
- pending_review
- approved
- rejected
- published
- unpublished
- archived

## Endpoints
Owner:
- `POST /v1/owner/listings`
- `GET /v1/owner/listings`
- `GET /v1/owner/listings/:id`
- `PATCH /v1/owner/listings/:id`
- `DELETE /v1/owner/listings/:id`
- `POST /v1/owner/listings/:id/submit-review`
- `POST /v1/owner/listings/:id/publish`
- `POST /v1/owner/listings/:id/unpublish`

Public:
- `GET /v1/public/listings`
- `GET /v1/public/listings/:slug`

## Search filters
- district
- city
- area
- property_type
- sale_or_rent
- min_price_lkr
- max_price_lkr
- bedrooms
- bathrooms
- min_land_size_perches
- ai_tour_available
- verified_owner

## Acceptance criteria
- Owner can create and manage own listing.
- Public visitor can search and view published listings without signup.
- Public response never exposes private exact address by default.

---

# GOAL 06 — Media service with local/mock storage

## Objective
Implement media upload sessions and media metadata.

## Implement
- Storage provider interface.
- Local storage provider for development.
- Firebase/GCS storage provider placeholder.
- Create upload session.
- Complete upload.
- Register media asset.
- Different visibility rules for:
  - photos
  - walkthrough videos
  - owner identity documents
  - property documents
  - generated tour assets
- Public/private storage path conventions.

## Endpoints
- `POST /v1/owner/media/upload-session`
- `POST /v1/owner/media/complete-upload`
- `GET /v1/owner/media/:id`
- `DELETE /v1/owner/media/:id`

## Storage path rules
Private:
- `/private/users/{userId}/documents/{documentId}/{filename}`
- `/private/properties/{propertyId}/raw-videos/{mediaId}/{filename}`
- `/private/properties/{propertyId}/verification/{documentId}/{filename}`

Public after publish:
- `/public/properties/{propertyId}/photos/{mediaId}/{filename}`
- `/public/tours/{tourId}/assets/{assetName}`
- `/public/tours/{tourId}/thumbs/{nodeId}.jpg`
- `/public/tours/{tourId}/manifest/tour_manifest.json`

## Acceptance criteria
- Owner can create upload session and complete upload.
- Media records are saved.
- Raw videos and documents are private.
- Public listing response only includes public/published media.

---

# GOAL 07 — Public visitor flow without signup

## Objective
Make the full visitor path work without account creation.

## Implement
- Public listing search.
- Public listing details.
- Public tour placeholder response.
- Anonymous lead submission.
- Anonymous analytics event submission.
- Anonymous visitor ID support through request body/header/cookie-compatible field.
- Basic spam/rate-limit placeholder.

## Public endpoints
- `GET /v1/public/listings`
- `GET /v1/public/listings/:slug`
- `GET /v1/public/tours/:slug`
- `POST /v1/public/listings/:id/leads`
- `POST /v1/public/analytics/events`

## Anonymous lead fields
- name
- phone
- email optional
- message
- visitor_id optional
- source

## Acceptance criteria
- A visitor can browse, view tour, and contact owner without login.
- Lead is saved with `buyer_user_id = NULL` and visitor/contact fields populated.
- Owner can later see the lead in owner dashboard after login.

---

# GOAL 08 — Verification service and trust score

## Objective
Implement owner/property verification workflow and trust score.

## Implement
- Owner identity verification submission.
- Property document submission.
- Admin review status.
- Trust score calculation.
- Trust indicators for public listing response.

## Document types
- nic
- passport
- business_registration
- deed
- survey_plan
- utility_bill
- tax_document
- lawyer_review_document

## Trust indicators
- phone_verified
- email_verified
- owner_identity_verified
- documents_uploaded
- location_verified
- ai_tour_available
- lawyer_reviewed

## Endpoints
Owner:
- `POST /v1/owner/verification/identity`
- `GET /v1/owner/verification/status`
- `POST /v1/owner/listings/:id/documents`
- `GET /v1/owner/listings/:id/documents`

Public:
- `GET /v1/public/listings/:id/trust-score`

Admin:
- `GET /v1/admin/verification`
- `POST /v1/admin/verification/:id/approve`
- `POST /v1/admin/verification/:id/reject`

## Acceptance criteria
- Owners can submit documents.
- Admin can approve/reject.
- Public listing can display trust indicators without exposing private documents.
- Do not claim “legally verified” unless lawyer_reviewed is approved.

---

# GOAL 09 — Payment service with mock gateway

## Objective
Implement payments for platform services using mock provider first.

## Important business rule
Do not process the full property sale payment. Only process platform service payments.

## Payment purposes
- verified_listing
- ai_tour
- featured_listing
- subscription
- credit_package
- manual_invoice

## Implement
- Payment provider interface.
- Mock payment provider.
- PayHere provider placeholder.
- WEBXPAY provider placeholder.
- Create payment order.
- Create mock checkout session.
- Mock webhook/payment success endpoint for local testing.
- Payment transactions.
- Webhook event storage.
- Invoice and invoice item creation.
- Refund and seller credit records.
- Idempotent webhook handling.

## Endpoints
Owner:
- `POST /v1/owner/payments/orders`
- `GET /v1/owner/payments/orders/:id`
- `POST /v1/owner/payments/orders/:id/checkout`
- `GET /v1/owner/payments/orders/:id/status`
- `GET /v1/owner/invoices`

Webhook/dev:
- `POST /v1/webhooks/mock-payment`

Admin:
- `GET /v1/admin/payments`
- `POST /v1/admin/payments/:id/refund`
- `POST /v1/admin/payments/:id/credit-owner`

## Acceptance criteria
- Owner can create an AI tour payment order.
- Mock checkout can mark payment success.
- Backend only trusts webhook/provider confirmation, not frontend success.
- Payments are idempotent.
- Refund and credit records are audit logged.

---

# GOAL 10 — Tour service and tour job lifecycle

## Objective
Implement tour jobs and status lifecycle.

## Implement
- Owner creates AI tour job for a listing video.
- Validate listing ownership.
- Validate video media asset exists and belongs to listing/owner.
- Tour job status transitions.
- Payment-required status after quality check passes.
- Public tour data endpoint.
- Owner/admin tour job status endpoints.

## Endpoints
Owner:
- `POST /v1/owner/listings/:id/tour-jobs`
- `GET /v1/owner/tour-jobs/:id`
- `POST /v1/owner/tour-jobs/:id/cancel`

Public:
- `GET /v1/public/tours/:slug`

Admin:
- `GET /v1/admin/tour-jobs`
- `GET /v1/admin/tour-jobs/:id`
- `POST /v1/admin/tour-jobs/:id/retry`
- `POST /v1/admin/tour-jobs/:id/cancel`

## Acceptance criteria
- Owner can create tour job from uploaded video.
- Job starts in valid status.
- Public tour endpoint returns 404/not ready until tour is published.
- Admin can inspect all tour jobs.

---

# GOAL 11 — Video quality checking worker

## Objective
Implement a mock/basic video quality check before asking owner to pay for AI tour.

## Implement
- Video quality checker interface.
- Mock/basic checker.
- Optional ffprobe/ffmpeg-based checks if available locally.
- Quality checks:
  - duration
  - file size
  - resolution if available
  - supported content type
  - brightness placeholder
  - shake/blur placeholder
- If quality fails, mark job as `quality_failed` with feedback.
- If quality passes, mark job as `payment_required` and create AI tour payment order.

## Acceptance criteria
- Bad video can fail with clear feedback.
- Good/mock video passes.
- Payment is requested only after quality check passes.
- 3D reconstruction does not start before payment success.

---

# GOAL 12 — Reconstruction service with mock provider

## Objective
Implement external 3D reconstruction abstraction and mock provider.

## Implement interface

```go
type ReconstructionProvider interface {
    CreateJob(ctx context.Context, input CreateReconstructionJobInput) (*ReconstructionJob, error)
    GetJobStatus(ctx context.Context, providerJobID string) (*ReconstructionJobStatus, error)
    GetAssets(ctx context.Context, providerJobID string) (*ReconstructionAssets, error)
    CancelJob(ctx context.Context, providerJobID string) error
    DeleteAssets(ctx context.Context, providerJobID string) error
}
```

## Implement providers
- MockReconstructionProvider
- TeleportProvider placeholder only; no real API calls yet
- FutureInternalGaussianSplatProvider placeholder

## Behavior
- When `payment.succeeded` for AI tour is received, start reconstruction.
- Mock provider creates fake asset records:
  - model.splat
  - preview.jpg
  - mock camera path JSON
- Store provider job in `reconstruction.provider_jobs`.
- Mark tour job status:
  - queued_for_reconstruction
  - reconstructing
  - reconstruction_failed
  - generating_manifest

## Acceptance criteria
- Paid tour job starts mock reconstruction.
- Mock reconstruction completes and creates asset metadata.
- Failed mock reconstruction can be simulated.
- No real provider API keys required.

---

# GOAL 13 — Walking point service and tour manifest

## Objective
Generate path-based walkable navigation from mock/provider camera path.

## Implement
- Walking point generator.
- Generate room records.
- Generate node records.
- Generate node edge records.
- Generate hotspot records placeholder.
- Create `tour_manifest.json`.
- Store manifest path in `tour.tours`.
- Owner/admin can edit walking points later.

## Tour manifest format

```json
{
  "tour_id": "tour_123",
  "property_id": "property_123",
  "version": 1,
  "asset": {
    "type": "gaussian_splat",
    "format": "splat",
    "url": "https://cdn.example.com/public/tours/tour_123/assets/model.splat"
  },
  "start_node_id": "node_entrance",
  "rooms": [
    {
      "id": "room_living",
      "name": "Living Room",
      "type": "living_room",
      "node_ids": ["node_living_1"]
    }
  ],
  "nodes": [
    {
      "id": "node_entrance",
      "room_id": "room_entrance",
      "position": [0, 1.6, 0],
      "rotation": [0, 90, 0],
      "next": ["node_living_1"],
      "thumbnail_url": "https://cdn.example.com/public/tours/tour_123/thumbs/node_entrance.jpg"
    }
  ],
  "hotspots": []
}
```

## Endpoints
Owner/Admin:
- `GET /v1/owner/tours/:id/nodes`
- `POST /v1/owner/tours/:id/nodes`
- `PATCH /v1/owner/tours/:id/nodes/:nodeId`
- `DELETE /v1/owner/tours/:id/nodes/:nodeId`
- `POST /v1/owner/tours/:id/edges`
- `DELETE /v1/owner/tours/:id/edges/:edgeId`

Public:
- `GET /v1/public/tours/:slug/manifest`

## Acceptance criteria
- A completed mock reconstruction results in a valid tour manifest.
- Public manifest is accessible only if tour/listing is published.
- Nodes and edges are saved in database.
- Buyer can navigate using node `next` values.

---

# GOAL 14 — AI metadata service with mock provider

## Objective
Generate AI-assisted listing metadata without real AI API yet.

## Implement interface

```go
type AIMetadataProvider interface {
    GenerateListingDescription(ctx context.Context, input ListingDescriptionInput) (*ListingDescriptionOutput, error)
    TranslateListing(ctx context.Context, input TranslateListingInput) (*TranslateListingOutput, error)
    DetectRooms(ctx context.Context, input RoomDetectionInput) (*RoomDetectionOutput, error)
    SuggestHotspots(ctx context.Context, input HotspotSuggestionInput) (*HotspotSuggestionOutput, error)
}
```

## Implement providers
- MockAIProvider
- OpenAIProvider placeholder only

## Generate
- English listing description
- Sinhala translation placeholder
- Tamil translation placeholder
- room labels
- feature list
- hotspots
- buyer summary

## Acceptance criteria
- AI jobs are recorded in `ai.ai_jobs`.
- Generated metadata is saved in `ai.generated_metadata`.
- Listing translations table is updated.
- No real API key required.

---

# GOAL 15 — Lead service for anonymous visitors and owner dashboard

## Objective
Allow visitors to contact owners without signing up.

## Implement
- Anonymous public lead creation.
- Owner lead list.
- Owner lead detail.
- Owner lead status updates.
- Basic spam/rate limit placeholder.
- Notification event when new lead is created.

## Lead statuses
- new
- contacted
- visit_scheduled
- closed
- spam
- archived

## Public endpoint
- `POST /v1/public/listings/:id/leads`

## Owner endpoints
- `GET /v1/owner/leads`
- `GET /v1/owner/leads/:id`
- `PATCH /v1/owner/leads/:id/status`

## Acceptance criteria
- Visitor can create lead without signup.
- Owner can see leads for own listings only.
- Public lead creation does not expose owner private data.
- New lead creates notification event.

---

# GOAL 16 — Search service using PostgreSQL

## Objective
Implement public property search using PostgreSQL first.

## Implement
- Search published listings only.
- Filters:
  - district
  - city
  - area
  - property_type
  - sale_or_rent
  - price range
  - bedrooms
  - bathrooms
  - land size
  - AI tour available
  - verified owner/trust score
- Pagination.
- Sort:
  - newest
  - price_low_to_high
  - price_high_to_low
  - featured first placeholder
- Future search adapter placeholder for Meilisearch/Typesense/Elasticsearch.

## Endpoint
- `GET /v1/public/search/listings`

## Acceptance criteria
- Visitors can search without signup.
- Only published listings are returned.
- Private exact address is not returned.
- Search response includes badges such as AI tour available and trust score summary.

---

# GOAL 17 — Notification service with mock providers

## Objective
Implement notification outbox and mock delivery.

## Implement
- Notification provider interfaces:
  - email
  - SMS
  - WhatsApp
  - Firebase Cloud Messaging placeholder
- Mock providers.
- Notification outbox table usage.
- Notification event handler.

## Notification events
- lead.created.v1
- payment.succeeded.v1
- payment.failed.v1
- tour.ready_for_review.v1
- listing.approved.v1
- listing.rejected.v1
- verification.approved.v1
- verification.rejected.v1

## Acceptance criteria
- Events create notification outbox records.
- Mock notification worker marks records as sent.
- No real SMS/WhatsApp/email API needed.

---

# GOAL 18 — Analytics service for visitors and listings

## Objective
Track visitor behavior without requiring signup.

## Implement
- Anonymous analytics event ingestion.
- Store raw events.
- Aggregate daily property stats.
- Track:
  - listing_view
  - tour_open
  - room_click
  - hotspot_click
  - lead_submitted
  - contact_owner_click
  - whatsapp_click
- Owner analytics endpoint.
- Admin analytics summary endpoint.

## Public endpoint
- `POST /v1/public/analytics/events`

## Owner endpoint
- `GET /v1/owner/listings/:id/analytics`

## Admin endpoint
- `GET /v1/admin/analytics/overview`

## Acceptance criteria
- Visitor analytics works without signup.
- Owner can see analytics for own listing only.
- Admin can see platform overview.
- Daily aggregate job works locally.

---

# GOAL 19 — Admin service and audit logs

## Objective
Implement admin review workflows and audit logging.

## Implement
- Admin listing review.
- Admin verification review.
- Admin tour job review.
- Admin payment/refund review.
- Admin user management.
- Audit log for every admin action.

## Endpoints
- `GET /v1/admin/listings`
- `GET /v1/admin/listings/:id`
- `POST /v1/admin/listings/:id/approve`
- `POST /v1/admin/listings/:id/reject`
- `GET /v1/admin/verification`
- `POST /v1/admin/verification/:id/approve`
- `POST /v1/admin/verification/:id/reject`
- `GET /v1/admin/tour-jobs`
- `POST /v1/admin/tour-jobs/:id/retry`
- `GET /v1/admin/payments`
- `POST /v1/admin/payments/:id/refund`
- `GET /v1/admin/audit-logs`

## Acceptance criteria
- Non-admin users cannot access admin endpoints.
- Admin decisions update related entity statuses.
- Admin actions create audit logs.

---

# GOAL 20 — Event bus and outbox pattern

## Objective
Make async processes reliable and decoupled.

## Implement
- Event envelope standard:

```json
{
  "event_id": "uuid",
  "event_type": "payment.succeeded.v1",
  "occurred_at": "timestamp",
  "producer": "payment-service",
  "payload": {}
}
```

- Event outbox table or service-local outbox support.
- Local event bus using Redis Streams/NATS.
- Idempotent event handlers.
- Retry handling.
- Dead-letter queue placeholder.

## Required events
- media.video_uploaded.v1
- video.quality_check_passed.v1
- video.quality_check_failed.v1
- payment.order_created.v1
- payment.succeeded.v1
- payment.failed.v1
- tour.generation_requested.v1
- reconstruction.job_created.v1
- reconstruction.completed.v1
- reconstruction.failed.v1
- walking_points.generated.v1
- ai_metadata.completed.v1
- tour.ready_for_review.v1
- listing.published.v1
- lead.created.v1
- notification.requested.v1

## Acceptance criteria
- Events are published after database commit.
- Handlers are idempotent.
- Failed handlers can retry.
- Event docs are updated.

---

# GOAL 21 — Full AI tour workflow integration

## Objective
Connect the whole AI tour pipeline end to end using mocks.

## End-to-end flow
1. Owner creates listing.
2. Owner uploads walkthrough video.
3. Owner creates tour job.
4. Video quality check runs.
5. If passed, payment order is created.
6. Owner pays with mock gateway.
7. Payment webhook marks success.
8. Reconstruction mock job starts.
9. Reconstruction completes with fake asset.
10. Walking points are generated.
11. AI metadata is generated.
12. Tour manifest is created.
13. Tour is ready for review.
14. Owner/admin publishes listing/tour.
15. Visitor views tour without signup.

## Acceptance criteria
- The full flow works locally without external APIs.
- Status transitions are correct.
- Public tour manifest is unavailable before publish and available after publish.
- Logs show each step clearly.

---

# GOAL 22 — Security hardening

## Objective
Harden auth, authorization, media access, and public/private data separation.

## Implement
- Role-based access control.
- Owner ownership checks.
- Admin checks.
- Public/private response DTO separation.
- Signed URL placeholder for private media.
- File type validation.
- File size validation.
- Payment webhook signature placeholder.
- Idempotency keys for sensitive operations.
- Rate limit public lead and analytics endpoints.

## Acceptance criteria
- Visitors cannot access private owner/admin data.
- Owners cannot access other owners’ listings/leads/media.
- Admin-only endpoints are protected.
- Private document paths are never included in public responses.

---

# GOAL 23 — API documentation and OpenAPI

## Objective
Create clear API documentation for frontend integration.

## Implement
- OpenAPI spec or Markdown API docs.
- Include public visitor endpoints.
- Include owner endpoints.
- Include admin endpoints.
- Include request/response examples.
- Include auth requirements per endpoint.
- Include error codes.

## Acceptance criteria
- Frontend developer can integrate using docs.
- Visitor no-signup endpoints are clearly marked public.
- Payment/tour lifecycle endpoints are documented.

---

# GOAL 24 — Testing and local demo seed

## Objective
Make the backend easy to test and demonstrate.

## Implement
- Unit tests for important services.
- Integration tests for DB repositories.
- End-to-end test for visitor flow.
- End-to-end test for owner listing + AI tour mock workflow.
- Seed data:
  - admin user
  - owner user
  - sample published listings
  - sample unpublished listing
  - sample tour manifest
  - sample leads

## Acceptance criteria
- `make test` passes.
- Local seed creates usable demo data.
- Public search returns sample listings without login.
- Owner can view own leads.
- Admin can review pending listing.

---

# GOAL 25 — Production readiness pass

## Objective
Prepare backend for later real API integrations and deployment.

## Implement
- Environment-based configuration.
- Provider selection by env:
  - mock
  - payhere placeholder
  - webxpay placeholder
  - openai placeholder
  - teleport placeholder
  - firebase placeholder
- Graceful shutdown.
- Health/readiness endpoints per service.
- Structured logs.
- Metrics placeholders.
- Migration command docs.
- Deployment notes.

## Acceptance criteria
- Backend still runs fully with mock providers.
- Real provider placeholders are isolated and easy to implement later.
- No secrets are committed.
- README explains how to switch providers later.

---

# Final backend acceptance checklist

The backend is considered MVP-complete when:

- Visitors can search listings without signup.
- Visitors can view property details without signup.
- Visitors can view published tour manifest without signup.
- Visitors can submit leads/contact owner without signup.
- Owners can sign up/login through mock auth.
- Owners can create and manage listings.
- Owners can upload media metadata and videos.
- Owners can start AI tour workflow.
- Video quality check runs before payment.
- Payment is required before reconstruction.
- Mock payment works.
- Mock reconstruction works.
- Walking points and tour manifest are generated.
- AI metadata mock works.
- Owners can see leads.
- Admin can approve/reject listings and verification.
- Admin can inspect tour jobs and failed jobs.
- Payments, refunds, credits, and invoices are recorded.
- Analytics works for anonymous visitors.
- Private documents are protected.
- Public APIs do not leak private data.
- Docker local development works.
- Tests pass.
- API docs are available.
