# Backend Goals Progress

This file tracks evidence against `BACKEND_GOALS_CODEX.md`. It is intentionally conservative: a goal is only marked complete when current code and tests prove the requested behavior at the goal's scope.

## Proven Complete

- GOAL 00 Repository/Docker/local foundation: complete. Evidence: `infra/docker-compose.yml`, service Dockerfiles, `Makefile`, README, `.env.example`, `/health` route, `docker compose -f infra/docker-compose.yml config --quiet`, `docker compose -f infra/docker-compose.yml up -d --build`, and `docker compose -f infra/docker-compose.yml --profile all-services up -d --build`.
- GOAL 01 Database foundation: complete. Evidence: `migrations/000001_init.up.sql`, `migrations/000001_init.down.sql`, `packages/go-common/database/migration_contract_test.go`, and live Postgres `migrate-root-up`, `migrate-root-down`, `migrate-root-up` verification.
- GOAL 02 Shared backend libraries: complete for MVP. Evidence: shared packages for config, logger, errors, response, pagination, ids, auth, roles, statuses, events, database connection/transaction, storage, idempotency, and validation.
- GOAL 03 API Gateway route/auth structure: complete for MVP. Evidence: `services/api-gateway/internal/routes/router_registration.go`, mock/Firebase verifier, RBAC helpers, request IDs, logging, and public rate-limit middleware.
- GOAL 04 User service: DB-backed runtime implemented for user upsert/current user, owner/buyer profiles including owner `PATCH`, role assignment, and admin suspend/activate. Evidence: `services/user-service/internal/repository`, `services/user-service/internal/httpapi`, service tests.
- GOAL 05 Listings: DB-backed runtime implemented for owner listing creation/list/detail/update/delete/status changes, public search/detail, land-size filters, trust seed, and `listing.published.v1`. Evidence: listing-service repository/httpapi tests.
- GOAL 06 Media: DB-backed runtime implemented for upload sessions, private-by-default media assets, owner media fetch, and owner private media delete. Evidence: media-service repository/httpapi tests.
- GOAL 07 Public visitor no-signup flow: complete in gateway MVP and DB-backed lead/search/analytics services. Evidence: `TestPublicVisitorFlowWithoutSignup`, lead/search/analytics tests.
- GOAL 08 Verification/trust score: DB-backed runtime implemented for owner identity/documents, admin review, public trust score, trust score updates, and notification events. Evidence: verification-service repository/httpapi tests.
- GOAL 09 Payments/mock gateway: DB-backed runtime implemented for platform-purpose orders, checkout/status, owner invoices, idempotent mock success/failure webhooks, transactions, invoices, refund/credit records, and notification events. Evidence: payment/admin-service tests.
- GOAL 10 Tour jobs/lifecycle: DB-backed runtime implemented for owner tour jobs, owner publish, public published tour reads, admin inspection/retry/cancel, quality status transitions, and payment-required flow. Evidence: tour-service/admin-service tests.
- GOAL 11 Video quality checks: async DB-backed tour worker consumes quality-check events, runs the basic checker, creates AI-tour payment orders only after pass, and records failures. Evidence: tour-service quality and worker tests.
- GOAL 12 Reconstruction: async DB-backed reconstruction worker consumes `payment.succeeded.v1`, uses the mock provider, records provider jobs/assets, and emits reconstruction events. Evidence: reconstruction-service worker tests and repository implementation.
- GOAL 13 Walking points/manifest: async DB-backed walking-point worker creates rooms, nodes, edges, hotspots, and manifest path after reconstruction; owner node/edge edit endpoints are implemented. Evidence: walking-point-service worker/httpapi tests and repository implementation.
- GOAL 14 AI metadata: async DB-backed AI metadata worker uses the mock provider, saves generated metadata/translations, marks tours ready for review, and emits notification events. Evidence: ai-metadata-service worker tests and repository implementation.
- GOAL 15 Leads: DB-backed runtime implemented for anonymous lead creation, owner list/detail/status, and notification events. Evidence: lead-service tests.
- GOAL 16 Search: DB-backed public search service and listing-service search query implemented with filters, pagination, trust score, and private-location exclusion. Evidence: search-service/listing-service tests.
- GOAL 17 Notifications: DB-backed notification outbox worker handles `notification.requested.v1`, creates idempotent outbox rows by `source_event_id`, sends through mock providers, and marks sent/failed. Evidence: notification-service repository/worker tests.
- GOAL 18 Analytics: DB-backed runtime implemented for anonymous event ingestion, daily aggregate upsert, owner listing analytics, and admin analytics overview. Evidence: analytics-service tests.
- GOAL 19 Admin/audit: DB-backed runtime implemented for listing/verification/tour/payment/user admin workflows and audit logs. Evidence: admin-service repository/httpapi tests.
- GOAL 20 Event bus/outbox: shared envelope, PostgreSQL outbox, typed consumer outbox, dispatcher retry/dead-letter behavior, and idempotent notification handling are implemented. Evidence: `packages/go-common/events` tests and worker tests across services.
- GOAL 21 Full mock AI tour workflow: complete in gateway MVP and service-backed async pipeline code from tour quality through AI metadata ready-for-review. Evidence: `TestOwnerAITourWorkflowPublishesManifestAfterWebhookAndPublish`, tour/reconstruction/walking/ai worker tests.
- GOAL 22 Security hardening: implemented for MVP with public/owner/admin route separation, ownership checks in repositories, private media/document defaults, public DTO separation, payment purpose validation, webhook idempotency, and rate-limit placeholders.
- GOAL 23 API documentation: complete in Markdown form. Evidence: `docs/api.md`.
- GOAL 24 Tests/demo seed: unit/service tests plus gateway e2e demo seed are implemented. Evidence: `services/api-gateway/internal/routes/seed_demo_data.go`, `.\scripts\test-backend.ps1`.
- GOAL 25 Production readiness: env-based configuration, provider placeholders, graceful shutdown, health/readiness endpoints, structured HTTP logs, migration docs, and deployment notes are present. Evidence: service mains, `.env.example`, docs.

## Verified Commands

- `.\scripts\test-backend.ps1`
- `mingw32-make test`
- `go vet ./packages/... ./services/...`
- `docker compose -f infra/docker-compose.yml config --quiet`
- `docker info --format '{{.ServerVersion}}'` -> `29.3.0`
- `docker compose -f infra/docker-compose.yml up -d --build`
- `docker compose -f infra/docker-compose.yml --profile all-services up -d --build`
- `.\scripts\migrate-root-up.ps1`
- `.\scripts\migrate-root-down.ps1`
- `.\scripts\migrate-root-up.ps1`
- `Invoke-RestMethod http://localhost:8080/health`

## Environment Note

This Windows environment exposes GNU Make as `mingw32-make`, so the Makefile `test` target was verified with `mingw32-make test`.
