# Repository Structure

```text
services/
  api-gateway/
  user-service/
  listing-service/
  media-service/
  tour-service/
  reconstruction-service/
  walking-point-service/
  ai-metadata-service/
  search-service/
  lead-service/
  payment-service/
  verification-service/
  notification-service/
  admin-service/
  analytics-service/
  document-service/
  billing-service/
frontend/
packages/
infra/
docs/
scripts/
```

Each service contains:

- `cmd/<service>/main.go`
- `internal/` packages where service-specific code lives.
- `migrations/0001_init.sql` when the service owns PostgreSQL state.
- `.env.example`
- `Dockerfile`

