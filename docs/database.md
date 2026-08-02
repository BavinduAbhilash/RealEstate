# Database Design

The current runtime uses one PostgreSQL database with schema-per-domain ownership. Local `.env.example` values intentionally point service-specific `*_DATABASE_URL` variables at the same `postgres` database because repositories still make explicit cross-schema reads during the MVP extraction phase.

Main schemas:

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
- `api_gateway`

Production may keep schema-per-domain on one managed PostgreSQL cluster initially, then split high-risk or high-traffic services only after cross-schema calls are replaced by service contracts/events. Pointing the current code at the unused per-service databases would fail because the repository SQL is schema-qualified; the migration tooling no longer pretends otherwise.

## Ownership Rules

- PostgreSQL is the system of record.
- Paired files under `migrations/` are the only executable source of truth. `000001` is the frozen baseline; later files add gateway reliability and high-traffic indexes.
- `public.schema_migrations` records version, checksum, application time, and execution time. The Go runner uses a PostgreSQL advisory lock and one transaction per version.
- Service migration folders are legacy extraction snapshots only. They are not applied by local or production automation.
- UUID references across services are allowed.
- Cross-service foreign keys are not allowed.
- Cross-schema writes are used only for MVP workflow orchestration and can be replaced by service APIs/events during extraction.
- Firestore projection writes happen after PostgreSQL commits.
- Cross-schema reads/writes are tracked extraction debt; no new cross-schema dependency is allowed without an architecture decision.

## Table Summary

- `app_user`: `users`, `roles`, `user_roles`, `owner_profiles`, `buyer_profiles`.
- `listing`: `properties`, `property_translations`, `property_locations`, `property_features`.
- `media`: `media_assets`, `upload_sessions`.
- `tour`: `tours`, `tour_jobs`, `tour_assets`, `tour_rooms`, `tour_nodes`, `tour_node_edges`, `tour_hotspots`.
- `reconstruction`: `provider_jobs`.
- `ai`: `ai_jobs`, `generated_metadata`.
- `lead`: `leads`, `lead_messages`.
- `payment`: `payment_orders`, `payment_transactions`, `payment_webhook_events`, `invoices`, `invoice_items`, `refunds`, `seller_credits`.
- `verification`: `owner_verifications`, `property_documents`, `property_trust_scores`.
- `notification`: `outbox`, `event_outbox`.
- `api_gateway`: `rate_limit_policies`, body-free `request_logs`, `idempotency_keys`, replay protection, trusted service clients and service-auth audit.
- `admin`: `admin_reviews`, `audit_logs`.
- `analytics`: `events`, `daily_property_stats`.

## Payment and Billing Split

`payment-service` owns money movement, provider webhooks, idempotency, transactions, refunds and credits.

`billing-service` owns the product catalog, subscriptions, invoice generation, invoice items and invoice state. Billing creates a payment order through payment-service instead of writing payment tables.

The present invoice repository remains in payment-service; moving it to billing-service requires an expand/backfill/switch/contract migration and API/event boundary, not only a database URL change.

See [`migrations/README.md`](../migrations/README.md) for source precedence, file rules, safe rollout, rollback, and ownership.
