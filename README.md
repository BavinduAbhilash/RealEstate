# CryptoGate Real Estate Platform

Sri Lankan real estate listing platform for owner-direct property listings, media uploads, AI-assisted descriptions, and generated walkable 3D tours.

This repository is scaffolded as a production-grade, MVP-executable monorepo:

- Go microservices with clear service ownership.
- Schema-per-domain PostgreSQL ownership today, with an explicit path to database-per-service extraction.
- Firebase Auth for identity.
- Firestore only for realtime projections such as notifications, chat, lead status, and tour status.
- Firebase Storage or GCS for media, private documents, raw videos, and published tour assets.
- Mock providers for reconstruction, AI metadata, and payments so local development works without real vendor APIs.

## Persistence Decision

PostgreSQL owns core business truth: users, listings, payments, invoices, verification, media references, tour jobs, tour manifests, audit logs, search index projections, and analytics aggregates.

Firebase is used where it is strongest:

- Firebase Auth: login and identity tokens.
- Firestore: realtime UX mirrors only.
- Firebase Storage/GCS: files and generated assets.

If Firestore and PostgreSQL disagree, PostgreSQL wins. Services publish events after committing PostgreSQL changes, then update Firestore projections.

See [docs/firebase-postgres-service-map.md](docs/firebase-postgres-service-map.md) for the service-by-service decision table.

## UI Source Of Truth

The reference UI lives in `walkestate-sri-lanka/` and must stay unchanged. The runnable split apps import its components, mock data, types, and CSS so the visual system remains aligned with that reference.

- Public and owner site: `frontend/`
- Admin panel: `frontend/admin-panel`
- Public dev port: `3000`
- Admin dev port: `3002`
- Local admin access code: `walkestate-admin-local`

Install and validate the split UI:

```powershell
.\scripts\install-walkestate-ui.ps1
.\scripts\test-walkestate-ui.ps1
```

Start the public web app:

```powershell
.\scripts\start-public-web.ps1
```

Start the admin panel:

```powershell
.\scripts\start-admin-panel.ps1
```

## Local Setup

Copy the example environment file:

```powershell
Copy-Item .env.example .env
```

Each service also has its own env example at `services/<service>/.env.example`. Use those for independent service deployment or Cloud Run/Kubernetes config.

Start local infrastructure and core services:

```powershell
docker compose -f infra/docker-compose.yml up --build
```

Start every service:

```powershell
docker compose -f infra/docker-compose.yml --profile all-services up --build
```

Start public/admin UI containers:

```powershell
docker compose -f infra/docker-compose.yml --profile ui up --build
```

Start the Firebase emulators too:

```powershell
docker compose -f infra/docker-compose.yml --profile firebase up --build
```

Run local migrations after Postgres is healthy:

```powershell
.\scripts\migrate-local.ps1
```

Validate the immutable paired migration stream and inspect applied versions:

```powershell
.\scripts\validate-migrations.ps1
.\scripts\migrate-status.ps1
```

Validate API/catalog/capacity alignment, OpenAPI semantics, and the load-test script:

```powershell
make validate-contracts
```

Apply the canonical schema-per-domain root migration used by the backend goals:

```powershell
.\scripts\migrate-root-up.ps1
```

The Makefile shortcuts mirror the local workflow:

```powershell
make dev
make migrate-up
make test
make lint
```

Run backend checks:

```powershell
.\scripts\test-backend.ps1
```

Run the legacy Next.js frontend checks:

```powershell
.\scripts\test-frontend.ps1
```

Start the frontend dev server on `http://127.0.0.1:3000`:

```powershell
.\scripts\start-frontend.ps1
```

Useful local URLs:

- API Gateway: `http://localhost:8080`
- MinIO Console: `http://localhost:9001`
- NATS: `localhost:4222`
- Firebase Emulator UI: `http://localhost:4000` when the `firebase` profile is running.

## Repository Layout

- `services/`: Go services and legacy extraction migration snapshots.
- `frontend/`: Next.js TypeScript frontend skeleton.
- `packages/`: shared proto/type/config placeholders.
- `infra/`: Docker Compose, Firebase rules, local database bootstrap, and GCP Terraform direction.
- `docs/`: architecture, database, events, API, Firebase, payment, deployment, and tour pipeline documents.
- `contracts/http/`: OpenAPI for all gateway routes plus the per-route capacity/SLO model.
- `cmd/migrate/`: transactional, advisory-locked, checksum-verifying migration runner.
- `tests/load/`: safe load-test entrypoint; distributed certification follows the traffic blueprint.

## API and capacity contracts

- [API design](docs/api.md)
- [API → logic → database repository structure](docs/repository-structure.md)
- [OpenAPI 3.1 contract](contracts/http/openapi.yaml)
- [Per-route capacity model](contracts/http/capacity.json)
- [Maximum-traffic blueprint](docs/api-traffic-blueprint.md)
- [Migration contract](migrations/README.md)

## Current MVP Scope

The backend includes API-named, exportable `api/<name> -> logic/<name> -> db/queries/<name>` slices, a catalog-driven gateway, repository-root-only schema migrations, provider interfaces, mock provider implementations, Firebase rules, storage rules, event catalog, and frontend route shells. Architecture tests reject generic source filenames and any migration directory under a service. Real vendor integrations are intentionally placeholders until credentials and contracts are chosen.

Local mock auth tokens:

- Owner: `Authorization: Bearer dev-owner`
- Second owner: `Authorization: Bearer dev-owner2`
- Admin: `Authorization: Bearer dev-admin`
- Super admin: `Authorization: Bearer dev-super-admin`

Public visitor endpoints under `/v1/public/...` require no authorization header.
