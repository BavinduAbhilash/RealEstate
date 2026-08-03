# Backend Goals Progress

This file tracks evidence against `BACKEND_GOALS_CODEX.md`. It is intentionally conservative: a goal is only marked complete when current code and tests prove the requested behavior at the goal's scope.

## Production API and migration redesign

- The gateway now has one executable catalog for all 63 external routes, grouped by system/public/webhook/owner/admin boundary. Each route declares stable ownership, authentication, traffic class, timeout, request-size, cache, concurrency, quota, and idempotency policy.
- Every HTTP API now has the same custom name across `internal/api/<name>`, `internal/logic/<name>`, and `internal/db/queries/<name>`, with name-prefixed files and an export manifest. `tests/architecture/service_layout_test.go` rejects missing layers, generic filenames, forbidden dependency directions, service-local migrations, legacy root packages, and API imports of SQL or DB implementations.
- `contracts/http/openapi.yaml` and `contracts/http/capacity.json` cover that exact catalog; tests fail on method/path, policy metadata, or capacity drift.
- The canonical database stream is paired, ordered, checksum-locked, transactionally applied under a PostgreSQL advisory lock, and reversible by bounded step. Incremental migrations add gateway policy/audit/idempotency/replay state, inbox reliability, worker leases, and traffic indexes.
- Every Go API inherits bounded server timeouts/header size, safe request IDs, recovery, security headers, structured request logs, and bounded PostgreSQL pools. Service metadata is redacted and disabled by default.
- Trusted proxy headers are accepted only from configured direct-peer CIDRs. Gateway webhooks use constant-time HMAC verification over the timestamp and raw body with a five-minute replay window, and production fails closed when the secret is absent.
- The 50,000 edge RPS / 10,000 regional-origin RPS model is a certification target, not an unbenchmarked claim. `docs/api-traffic-blueprint.md` defines topology, pod math, SLOs, overload, data, security, telemetry, load/peak/soak/failure gates, and expansion triggers.

## Proven Complete

- GOAL 00 Repository/Docker/local foundation: complete. Evidence: `infra/docker-compose.yml`, service Dockerfiles, `Makefile`, README, `.env.example`, `/health` route, `docker compose -f infra/docker-compose.yml config --quiet`, `docker compose -f infra/docker-compose.yml up -d --build`, and `docker compose -f infra/docker-compose.yml --profile all-services up -d --build`.
- GOAL 01 Database foundation: complete. Evidence: `migrations/000001_init.up.sql`, `migrations/000001_init.down.sql`, `packages/go-common/database/migration_contract_test.go`, and live Postgres `migrate-root-up`, `migrate-root-down`, `migrate-root-up` verification.
- GOAL 02 Shared backend libraries: complete for MVP. Evidence: shared packages for config, logger, errors, response, pagination, ids, auth, roles, statuses, events, database connection/transaction, storage, idempotency, and validation.
- GOAL 03 API Gateway route/auth structure: complete for the current external inventory. Evidence: catalog-driven registration, OpenAPI/capacity drift tests, Firebase/mock verifier, RBAC and object-scope checks, request IDs, traffic-class quotas, concurrency gates, cache controls, body limits, deadlines, and idempotency-key enforcement.
- GOAL 04 User service: DB-backed runtime implemented for user upsert/current user, owner/buyer profiles including owner `PATCH`, role assignment, and admin suspend/activate. Evidence: named tasks under `services/user-service/internal/api`, logic use cases, DB query adapters, and service tests.
- GOAL 05 Listings: DB-backed runtime implemented for owner listing creation/list/detail/update/delete/status changes, public search/detail, land-size filters, trust seed, and `listing.published.v1`. Evidence: listing-service API/logic/DB tests.
- GOAL 06 Media: DB-backed runtime implemented for upload sessions, private-by-default media assets, owner media fetch, and owner private media delete. Evidence: media-service API/logic/DB tests.
- GOAL 07 Public visitor no-signup flow: complete in gateway MVP and DB-backed lead/search/analytics services. Evidence: `TestPublicVisitorFlowWithoutSignup`, lead/search/analytics tests.
- GOAL 08 Verification/trust score: DB-backed runtime implemented for owner identity/documents, admin review, public trust score, trust score updates, and notification events. Evidence: verification-service API/logic/DB tests.
- GOAL 09 Payments/mock gateway: DB-backed runtime implemented for platform-purpose orders, checkout/status, owner invoices, idempotent mock success/failure webhooks, transactions, invoices, refund/credit records, and notification events. Evidence: payment/admin-service tests.
- GOAL 10 Tour jobs/lifecycle: DB-backed runtime implemented for owner tour jobs, owner publish, public published tour reads, admin inspection/retry/cancel, quality status transitions, and payment-required flow. Evidence: tour-service/admin-service tests.
- GOAL 11 Video quality checks: async DB-backed tour worker consumes quality-check events, runs the basic checker, creates AI-tour payment orders only after pass, and records failures. Evidence: tour-service quality and worker tests.
- GOAL 12 Reconstruction: async DB-backed reconstruction worker consumes `payment.succeeded.v1`, uses the mock provider, records provider jobs/assets, and emits reconstruction events. Evidence: reconstruction-service worker tests and repository implementation.
- GOAL 13 Walking points/manifest: async DB-backed walking-point worker creates rooms, nodes, edges, hotspots, and manifest path after reconstruction; owner node/edge edit endpoints are implemented. Evidence: walking-point-service API, logic worker, DB adapter, and tests.
- GOAL 14 AI metadata: async DB-backed AI metadata worker uses the mock provider, saves generated metadata/translations, marks tours ready for review, and emits notification events. Evidence: ai-metadata-service worker tests and repository implementation.
- GOAL 15 Leads: DB-backed runtime implemented for anonymous lead creation, owner list/detail/status, and notification events. Evidence: lead-service tests.
- GOAL 16 Search: DB-backed public search service and listing-service search query implemented with filters, pagination, trust score, and private-location exclusion. Evidence: search-service/listing-service tests.
- GOAL 17 Notifications: DB-backed notification outbox worker handles `notification.requested.v1`, creates idempotent outbox rows by `source_event_id`, sends through mock providers, and marks sent/failed. Evidence: notification-service repository/worker tests.
- GOAL 18 Analytics: DB-backed runtime implemented for anonymous event ingestion, daily aggregate upsert, owner listing analytics, and admin analytics overview. Evidence: analytics-service tests.
- GOAL 19 Admin/audit: DB-backed runtime implemented for listing/verification/tour/payment/user admin workflows and audit logs. Evidence: admin-service API/logic/DB tests.
- GOAL 20 Event bus/outbox: shared envelope, PostgreSQL outbox, typed consumer outbox, dispatcher retry/dead-letter behavior, and idempotent notification handling are implemented. Evidence: `packages/go-common/events` tests and worker tests across services.
- GOAL 21 Full mock AI tour workflow: complete in gateway MVP and service-backed async pipeline code from tour quality through AI metadata ready-for-review. Evidence: `TestOwnerAITourWorkflowPublishesManifestAfterWebhookAndPublish`, tour/reconstruction/walking/ai worker tests.
- GOAL 22 Security hardening: implemented for the current boundary with public/owner/admin separation, ownership checks, private media/document defaults, public DTO separation, payment validation, webhook replay protection, bounded resources, hardened HTTP defaults, cache separation, and route-specific rate/concurrency controls.
- GOAL 23 API documentation: complete for the current gateway inventory in OpenAPI 3.1 plus Markdown design rules and a machine-readable per-route capacity model.
- GOAL 24 Tests/demo seed: unit/service tests plus gateway e2e demo seed are implemented. Evidence: `services/api-gateway/internal/db/memory/seed_demo_data.go`, `.\scripts\test-backend.ps1`.
- GOAL 25 Production readiness: the repository now includes bounded runtime defaults, graceful shutdown, internal health/readiness, structured HTTP logs, immutable migration tooling, deployment/capacity guidance, and load-test gates. The declared maximum remains conditional on production-like peak, soak, and dependency-failure certification.

## Verified Commands

- `go test ./...`
- `go vet ./cmd/... ./packages/... ./services/... ./tests/...`
- `go test -race ./services/api-gateway/internal/api ./packages/go-common/httpservice ./packages/go-common/migrations ./tests/architecture`
- `go run ./cmd/migrate -command validate -dir migrations`
- `.\scripts\validate-migrations.ps1`
- `npx --yes @redocly/cli@2.43.2 lint contracts/http/openapi.yaml`
- `node --check tests/load/gateway-smoke.js`
- `npm run lint` and `npm run build` in `frontend/` and `frontend/admin-panel/`
- `.\scripts\test-backend.ps1`
- `mingw32-make test`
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
