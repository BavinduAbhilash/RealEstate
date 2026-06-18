# Database Design

The MVP uses one PostgreSQL database with schema-per-domain ownership. Local `.env.example` values point service-specific `*_DATABASE_URL` variables at the same `postgres` database so each service can use its own schema while still running from one local Postgres container.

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

Production can keep this as schema-per-domain on one Cloud SQL instance for MVP, then split high-risk or high-traffic services into separate databases later.

## Ownership Rules

- PostgreSQL is the system of record.
- Root migration `migrations/000001_init.up.sql` creates the MVP schemas and shared local tables.
- Service migration folders are kept for future extraction, but current local runtime targets the root schema-per-domain database.
- UUID references across services are allowed.
- Cross-service foreign keys are not allowed.
- Cross-schema writes are used only for MVP workflow orchestration and can be replaced by service APIs/events during extraction.
- Firestore projection writes happen after PostgreSQL commits.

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
- `admin`: `admin_reviews`, `audit_logs`.
- `analytics`: `events`, `daily_property_stats`.

## Payment and Billing Split

`payment-service` owns money movement, provider webhooks, idempotency, transactions, refunds and credits.

`billing-service` owns the product catalog, subscriptions, invoice generation, invoice items and invoice state. Billing creates a payment order through payment-service instead of writing payment tables.
