# HTTP API design

The canonical external contract is [`contracts/http/openapi.yaml`](../contracts/http/openapi.yaml). It contains every one of the 63 routes currently registered by the API gateway. Tests parse the YAML and compare method, path, stable route name, owning service, auth mode, and traffic class with the executable catalog.

Implementation is organized as extractable API-named slices. Each API has matching `internal/api/<name>`, `internal/logic/<name>`, and `internal/db/queries/<name>` paths plus `<name>_slice.json`. Use `scripts/export-api-slice.ps1` to export one slice and its local compile-time dependency closure.

## Code layout

```text
services/api-gateway/internal/
  api/
    <named-task>/
      dto/                # public request/response types
      handlers/           # HTTP adapters for this task
      routes/             # route and policy declarations
    route_catalog.go      # composes every named task catalog
    routepolicy/          # auth, traffic, timeout, body and cache metadata
  logic/gateway/          # use cases and database-facing ports
  db/memory/              # replaceable local persistence adapter
contracts/http/
  openapi.yaml            # external API contract
  capacity.json           # per-route capacity/SLO envelope
```

Every database-backed service follows the same `api -> logic -> db` dependency direction. API packages cannot import database implementations or `database/sql`; the architecture contract in `tests/architecture` rejects that drift. Operational liveness routes are the deliberate exception: they remain transport-owned and never query the database, while readiness may call bounded dependency probes.

Adding a route requires all of the following in the same change:

1. add it to the correct route group with one owner, auth mode, traffic class, timeout, body limit, cache rule, and idempotency decision;
2. add the operation to OpenAPI;
3. add its sustained/peak/origin target to `capacity.json`;
4. add authorization, validation, and ownership tests;
5. add a migration only if the owning service needs new durable state.

## Stable response contract

Success:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "request_id": "019..."
}
```

Error:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "request validation failed",
    "details": {}
  },
  "request_id": "019..."
}
```

The v1 envelope is retained for client compatibility. A future media type/version may adopt [RFC 9457 Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html); do not change v1 errors in place.

## Request rules

- `X-Request-ID` is accepted only when it is printable and at most 128 bytes; otherwise the server replaces it.
- `Authorization: Bearer <Firebase ID token>` is required for owner/admin operations.
- `Idempotency-Key` is the production contract for mutating owner/admin/payment operations. Keys are scoped to subject plus route and may be reused only for byte-equivalent intent.
- The gateway rejects missing or malformed idempotency keys. Each owning service must atomically claim the key and persist/replay the exact result from `api_gateway.idempotency_keys`; header validation alone is not replay protection.
- JSON request bodies are capped at 1 MiB at the gateway. Media bytes use signed object-storage uploads and never pass through the API process.
- Unknown JSON fields are rejected by handlers using strict decoding.
- Collection limits are capped at 100. New high-cardinality endpoints use opaque cursor pagination; existing page-number compatibility remains until clients migrate.
- Public cacheable reads emit `Cache-Control: public, max-age=30, stale-while-revalidate=60`. Personalized and error responses must not be shared-cacheable.
- Client quotas return `RateLimit`, `RateLimit-Policy`, legacy `X-RateLimit-*`, and `Retry-After` on rejection. Rate-limit hints are not capacity guarantees.
- `TRUST_PROXY_HEADERS` stays false unless the immediate load balancer is trusted and overwrites forwarded headers. When enabled, `TRUSTED_PROXY_CIDRS` must contain every permitted direct proxy; forwarded addresses from any other peer are ignored. The local limiter caps per-shard client keys and fails excess unseen keys into a shared overflow quota instead of allowing unbounded memory growth.
- Webhooks require `X-Webhook-Timestamp` and `X-Webhook-Signature: sha256=<hex>` outside local/test. The gateway verifies HMAC-SHA256 over `<timestamp>.<raw body>` with `WEBHOOK_HMAC_SECRET`, compares in constant time, and rejects timestamps outside the five-minute replay window. Provider-specific signature validation still belongs to the payment service.

## Authentication and authorization

| Auth mode | Boundary |
|---|---|
| `public` | No identity required; source, bot, body, and business-flow limits still apply |
| `authenticated` | Any valid identity |
| `owner` | `OWNER` plus object ownership checks in the owning repository |
| `admin` | `ADMIN` or `SUPER_ADMIN`, with immutable audit evidence for decisions |

Authentication never replaces object-level authorization. Repositories must scope every owner read/write by the authenticated user ID. Public DTOs must not select private address, private storage path, identity evidence, provider payload, or admin-only fields.

`/healthz` and `/readyz` on individual services are orchestrator-only endpoints and must not be routed through public ingress. `/v1/meta` is disabled by default; `EXPOSE_SERVICE_META=true` enables a redacted, `no-store` response for isolated diagnostics.

## Traffic and overload behavior

The gateway applies both per-subject/source request quotas and per-process concurrency limits. Quota exhaustion returns `429 RATE_LIMITED`; concurrency exhaustion returns `503 OVERLOADED`. Production deployments additionally require a WAF/edge quota and a distributed Redis-compatible policy store so quotas remain global across replicas. The in-process sharded limiter is the local/fail-safe layer.

See [`api-traffic-blueprint.md`](api-traffic-blueprint.md) for the maximum design envelope, autoscaling, storage, failure, security, and validation plan.
