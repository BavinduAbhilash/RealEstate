# Database migrations

This directory is the only executable schema source for the current deployment model: one PostgreSQL database with a schema owned by each service. The layout follows the useful CryptoGate2 rules while preserving the already-published RealEstate baseline.

## Source precedence

1. Paired files in this directory define the deployed schema.
2. Repository code must follow those migrations.
3. `docs/database.md` explains ownership and cross-service boundaries.
4. `services/*/migrations/0001_init.sql` are legacy extraction snapshots. They are not applied by local or production automation and must not override this stream.

## File contract

```text
000001_init.up.sql
000001_init.down.sql
000002_api_gateway_core.up.sql
000002_api_gateway_core.down.sql
...
```

- A version has exactly one `.up.sql` and one `.down.sql` file.
- Applied files are immutable. The runner stores a SHA-256 checksum and refuses drift.
- The checksum covers both the up and down files; `status` shows applied/pending versions and fails on changed or missing files.
- Every migration executes in one transaction under a PostgreSQL advisory lock.
- `public.schema_migrations` records version, name, checksum, execution time, and timestamp.
- New migrations use one bounded concern: schema/table creation, reliability objects, indexes, backfill, or constraint validation.
- Cross-schema foreign keys are prohibited. Cross-service IDs are logical references.
- Secrets, bearer tokens, raw request/response bodies, raw IPs, and private keys are prohibited in audit tables.
- Run the tool as a dedicated deployment role that can create `pgcrypto`, schemas, tables, and indexes. Production application roles must receive only minimum runtime grants and never the DDL credential.

## Safe production changes

Use expand/contract:

1. Add nullable columns/tables/indexes that old code can ignore.
2. deploy dual-read/dual-write code when required;
3. backfill in bounded batches with checkpoints;
4. validate constraints separately;
5. switch reads;
6. remove old fields only in a later release.

For a large existing table, build an index with `CREATE INDEX CONCURRENTLY` in an explicitly non-transactional operational migration. The current runner intentionally rejects hidden non-transaction behavior; document and rehearse any exception.

## Commands

```powershell
.\scripts\validate-migrations.ps1
.\scripts\migrate-root-up.ps1
.\scripts\migrate-status.ps1
.\scripts\migrate-root-down.ps1 -Steps 1
```

`-All` on the down script is destructive and intended only for disposable local databases.
The CLI also refuses an unbounded `down`; pass a positive `-steps` value or the explicit `-all` flag.

## Ownership

| Schema | Owning runtime | Notes |
|---|---|---|
| `api_gateway` | api-gateway | Request policy, body-free request audit, replay and idempotency |
| `app_user` | user-service | Identities, profiles, roles |
| `listing` | listing-service | Listings and public/private location data |
| `media` | media-service | Upload sessions and media metadata |
| `verification` | verification-service | Identity/property evidence and trust score |
| `payment` | payment-service | Orders, provider evidence, refunds, current invoice implementation |
| `tour` | tour-service | Tour aggregate, jobs, assets and navigation graph |
| `reconstruction` | reconstruction-service | Reconstruction provider jobs |
| `ai` | ai-metadata-service | AI jobs and generated metadata |
| `lead` | lead-service | Visitor leads and messages |
| `analytics` | analytics-service | Raw events and aggregates |
| `admin` | admin-service | Moderation decisions and audit evidence |
| `notification` | notification-service | Delivery outbox, event outbox and inbox deduplication |
