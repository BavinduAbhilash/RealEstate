# API maximum-traffic blueprint

This is the measurable production design envelope for the current API, not a claim that an unbenchmarked deployment already sustains it. The route-by-route numbers live in [`contracts/http/capacity.json`](../contracts/http/capacity.json) and CI requires all 63 routes to be present. Per-route figures are standalone endpoint certification ceilings, not additive promises; aggregate edge/origin tests use the declared traffic-class mixes.

## Design envelope

| Scope | Sustained target | 15-minute peak | Notes |
|---|---:|---:|---|
| CDN/WAF/L7 edge | 15,000 RPS | 50,000 RPS | 100,000 concurrent connections, HTTP/2 or HTTP/3 |
| Regional origin APIs | 3,500 RPS | 10,000 RPS | After the public-read cache target of 90% |
| Headroom | — | 1.5× | Capacity is provisioned against peak × headroom |
| Availability | 99.9–99.99% | by traffic class | Payment/webhook and health have the stricter target |

This is one active region. Above 50,000 edge RPS or 10,000 origin RPS, add an independently tested region or shard before increasing quotas. Never infer maximum capacity from CPU limits alone; certify it with the load gates below.

### Traffic-class SLOs

| Class | p95 | p99 | Per-request timeout | Per-process concurrency | Typical route |
|---|---:|---:|---:|---:|---|
| health | 50 ms | 100 ms | 1 s | 1,000 | readiness/liveness |
| public-read | 200 ms | 500 ms | 3 s | 500 | listing search/detail, tour manifest |
| public-write | 300 ms | 750 ms | 5 s | 100 | lead and analytics ingestion |
| owner-read | 250 ms | 600 ms | 3 s | 300 | dashboards and resource detail |
| owner-write | 400 ms | 900 ms | 5 s | listing/media/graph mutation |
| compute | 500 ms | 1 s | 10 s | enqueue/cancel a tour job; never run AI inline |
| payment | 500 ms | 1.2 s | 10 s | create/checkout/status |
| webhook | 400 ms | 1 s | 10 s | verify, deduplicate, persist, enqueue, acknowledge |
| admin-read | 300 ms | 750 ms | 3 s | moderation lists and audit queries |
| admin-write | 500 ms | 1.2 s | 5 s | approve/reject/refund/retry |

Client quotas in the gateway are abuse/fairness controls and are deliberately much lower per subject than the aggregate numbers above. [OWASP API4:2023](https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/) calls for limits on execution time, memory, upload size, operations, page size, and third-party spend—not only requests per minute.

## Reference topology

```mermaid
flowchart LR
    Client --> DNS[Anycast DNS]
    DNS --> Edge[CDN + WAF + bot control + edge quota]
    Edge --> LB[Regional L7 load balancer]
    LB --> Gateway[Stateless API gateway pods]
    Gateway --> Redis[(Distributed cache + quota state)]
    Gateway --> Services[Domain API pods]
    Services --> Pooler[PgBouncer transaction pool]
    Pooler --> Primary[(PostgreSQL primary)]
    Services --> Replica[(Read replicas)]
    Services --> Bus[Durable event bus]
    Bus --> Workers[Autoscaled workers]
    Workers --> Object[(Object storage)]
    Services --> Telemetry[OpenTelemetry collector]
```

The gateway is the only public origin. Internal services accept signed gateway context over private networking; production should use workload identity plus mTLS. Strip all client-supplied internal context headers at the gateway.

## Scaling method

For each service, benchmark the maximum per-pod RPS that still satisfies the class p99 and error target. Then provision:

```text
required pods = ceil(origin peak RPS × 1.5 headroom / certified RPS per pod)
```

Cross-check with Little's Law:

```text
expected in-flight requests = arrival RPS × response time seconds
```

Example only: if a gateway pod certifies 500 RPS at the required p99, the regional 10,000 origin peak needs `ceil(10,000 × 1.5 / 500) = 30` ready pods. If search certifies 250 RPS and its origin peak is 3,000 RPS, it needs 18 ready pods. Replace these example pod rates with measured results.

Use [Kubernetes Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/) or the equivalent serverless controls with:

- minimum replicas sized for ordinary peak without cold starts;
- CPU target near 60%, plus request-concurrency and queue-lag custom metrics;
- scale-up stabilization of 0–30 seconds and aggressive doubling;
- scale-down stabilization of 5–10 minutes;
- pod disruption budgets and topology spread across at least three zones;
- max replicas constrained by database, cache, provider, and budget limits.

## Data path

### PostgreSQL

- The code now defaults to 25 open and 10 idle connections per process. At high replica counts, reduce this to roughly 10 and place PgBouncer in transaction mode. The sum of direct active pools must stay below 70% of database `max_connections`; reserve the rest for migrations, operators, and failover.
- Public search/detail reads use replicas or a search projection; payment, idempotency, moderation, and workflow transitions use the primary.
- The new composite/partial indexes cover published feeds, owner dashboards, worker claims, payment status, leads, analytics, audit, and outbox claims.
- Append-ordered request, analytics, and audit streams use BRIN where correlation is high. PostgreSQL documents BRIN as block-range summaries suited to physically correlated values: [BRIN indexes](https://www.postgresql.org/docs/current/brin.html).
- Start time partitioning only when retention/maintenance measurements justify it (for example, hundreds of GB or deletion vacuum pressure). Follow the official [PostgreSQL partitioning guidance](https://www.postgresql.org/docs/current/ddl-partitioning.html); do not partition every small table pre-emptively.
- Migrations run once, transactionally, under an advisory lock, and enforce applied checksums. Large online indexes require a rehearsed, explicitly non-transactional `CREATE INDEX CONCURRENTLY` operation.

### Cache and static assets

- CDN-cache public listing/detail/tour-manifest responses for 30 seconds with 60 seconds stale-while-revalidate. Invalidate by surrogate listing/tour key after publish/unpublish.
- Store image/video/tour bytes in object storage behind the CDN. APIs return signed upload/download metadata and never proxy file bytes.
- Redis-compatible storage owns distributed quotas, short-lived idempotency locks, hot search/detail caches, and request coalescing. PostgreSQL remains the durable record.
- Prevent cache stampedes with single-flight locking, randomized TTLs, and stale serving during refresh.

### Events and expensive work

- Tour reconstruction, quality checks, AI metadata, notifications, and aggregation execute asynchronously.
- The request transaction writes domain state and an outbox event; a dispatcher publishes with retry/jitter. Consumers insert an inbox record before applying a message so delivery is effectively-once at the business boundary.
- Autoscale workers from oldest-message age and lag, not API CPU. Define maximum queue age per workflow and a dead-letter replay runbook.
- Put hard spend/concurrency budgets around AI, SMS, payment, reconstruction, and other third-party providers.

## Resilience and overload

1. Edge WAF rejects malformed, abusive, oversized, and bot traffic before origin cost.
2. Per-client quotas return `429` plus `Retry-After`; global concurrency exhaustion returns `503` plus `Retry-After`.
3. Deadlines decrease down the call chain. No downstream timeout may exceed the caller's remaining deadline.
4. Retry at most twice, with exponential backoff and jitter, and only for idempotent reads or writes protected by an idempotency key.
5. Circuit-break failing providers and serve stale public data when safe.
6. Shed analytics, recommendations, and nonessential enrichment before payment, webhook, identity, or moderation integrity.
7. Keep a retry budget below 10% of normal traffic to prevent retry storms.
8. Test zone loss, Redis loss, read-replica lag, primary failover, event-bus delay, and provider timeouts.

## Security baseline

The route catalog and contract address the [OWASP API Security Top 10 2023](https://owasp.org/API-Security/editions/2023/en/0x10-api-security-risks/):

- object-level and function-level authorization at repositories and route auth modes;
- strict token validation, role checks, signed internal context, and short replay windows;
- public DTO allowlists and private media/document separation;
- body, header, page, rate, concurrency, timeout, and provider-spend limits;
- business-flow throttles for leads, checkout, refunds, verification, and compute jobs;
- declared OpenAPI inventory with no undocumented public endpoints;
- TLS, hardened headers, narrow CORS, secrets manager references, and no secrets/raw bodies in request audit;
- verified webhook signatures and durable event/provider deduplication.

## Observability and SRE gates

Instrument with the current [OpenTelemetry specification](https://opentelemetry.io/docs/specs/otel/) and preserve W3C trace context. At minimum export:

- request rate, status, duration histogram, response bytes, and in-flight requests by stable route name—not raw path;
- quota and concurrency rejections by traffic class;
- database pool wait duration, open/in-use connections, query duration, rows, lock waits, and replica lag;
- cache hits/misses, evictions, command latency, and hot keys;
- queue publish failures, lag, oldest age, retries, dead letters, and worker duration;
- provider latency/error/spend, idempotency hits/conflicts, and webhook duplicates;
- business rates for published listings, leads, payment success, tour completion, and moderation backlog.

Alert on multi-window error-budget burn, not isolated averages. Never use unbounded route IDs, user IDs, listing IDs, request IDs, or error strings as metric labels.

## Capacity certification

Run in an isolated production-like environment with representative data volume and provider mocks:

| Gate | Duration | Traffic | Pass condition |
|---|---:|---:|---|
| Contract smoke | 5 min | 1–10 RPS | all auth/status/envelope/header checks pass |
| Baseline | 15 min | 10% origin target | no errors; record per-pod saturation point |
| Load | 30 min | 100% sustained target | class p95/p99 and <0.1% unexpected errors |
| Peak | 15 min | declared peak | autoscaling succeeds; <1% overload responses; no data loss |
| Spike | 5 min | 3× instantaneous peak | controlled 429/503, recovery within 5 min |
| Soak | 8–24 h | 70% sustained | no memory/connection growth, lag, or latency drift |
| Failure | 30 min each | peak plus dependency fault | RTO/RPO and priority shedding behave as designed |

Promote the declared maximum only after the peak, soak, and failure gates pass twice on the release candidate. Re-run after schema/index changes, runtime upgrades, instance-type changes, or a 25% traffic-shape shift.

## Blueprint for every future API

Name a task after one business capability, such as `owner_listing_reviews` or `public_tour_search`; do not name it `handlers`, `common`, or only after an HTTP verb. A database-backed API must use this dependency direction:

```text
internal/api/<named-task>/
  <named-task>_slice.json  # exact transport/logic/data export identity
  dto/<named-task>_requests.go
  dto/<named-task>_responses.go
  handlers/<named-task>_handlers.go
  routes/<named-task>_routes.go
        |
        v
internal/logic/<named-task>/
  <named-task>_logic.go    # use case and API-owned persistence boundary
        |
        v
internal/db/queries/<named-task>/
  <named-task>_postgres_queries.go
```

The same API name is mandatory in all three layers and as the prefix of every source/manifest filename in the slice. Generic basenames such as `main.go`, `service.go`, `models.go`, `handlers.go`, `routes.go`, and `postgres.go` are rejected by architecture tests. A gateway or service may have custom-named composition and shared-policy packages, but those cannot contain a task's business handlers in place of its API package.

The API layer may import logic contracts, but never `internal/db`, SQL drivers, or `database/sql`. Logic does not know HTTP status codes. Database adapters do not accept HTTP DTOs. Background work follows `logic/workers -> logic ports -> db`; no API request runs AI, reconstruction, large media processing, or notification fan-out inline. `tests/architecture/service_layout_test.go` enforces the task folders and direction for the current services.

Health endpoints are a deliberate operational exception. Liveness stays transport-only and must not touch dependencies. Readiness may execute short, bounded probes, but it must not invoke a business use case or mutate state.

### Endpoint delivery checklist

1. Define the OpenAPI 3.1 operation, stable route name, owner, auth mode, traffic class, request/response DTOs, errors, and pagination before implementing it.
2. Add `dto`, `handlers`, and `routes` under one named task. Use strict decoding, field allowlists, normalized validation, and capped collection/page sizes.
3. Add a logic command/query, object-scope authorization, explicit ports, typed domain errors, and tests that do not require HTTP or PostgreSQL.
4. Add a parameterized database adapter. Bound every query, transaction, lock, result set, and connection wait. Use the primary for invariant-bearing writes and a replica/projection only where stale reads are safe.
5. For a schema change, add one paired repository-root migration with the next sequence, a reversible down path, ownership comments, and indexes matching real filters/order. Migration directories and SQL migration files under `services/` are prohibited. Rehearse large changes and never edit an applied migration; the checksum ledger will reject it.
6. Classify the route in the executable catalog and `capacity.json`: deadline, maximum body, per-client quota, process concurrency, cache policy, sustained/peak target, and idempotency decision are mandatory—not defaults left to inference.
7. Require a high-entropy idempotency key for retryable mutations and atomically persist intent/result. For webhooks, authenticate the raw body, enforce a replay window, deduplicate the provider event durably, commit before acknowledgement, and enqueue follow-up work.
8. Emit stable-route request metrics, traces, structured audit events, dependency duration, quota/concurrency rejection, and business outcome metrics. Never label telemetry with raw IDs, paths, bodies, tokens, or secrets.
9. Test DTO validation, handler status/envelope, authorization including cross-owner denial, logic rules, database queries/transactions, migration up/down, contract drift, cache separation, idempotency, webhook replay, overload, and dependency failure.
10. Pass baseline, peak, soak, and failure certification with representative data before raising the declared capacity. Record the measured per-pod RPS and limiting dependency in the release evidence.

### Security and standards control matrix

| Concern | Required control and evidence |
|---|---|
| OWASP API1/API3/API5 | object and property allowlists, ownership predicates on every object query, function-level role checks, negative authorization tests |
| OWASP API2 | issuer/audience/expiry token validation, narrow roles, workload identity for internal calls, no client-supplied trusted context |
| OWASP API4/API6 | bounded body/page/time/concurrency/queue/provider spend, business-flow quotas, controlled `429`/`503`, peak and spike tests |
| OWASP API7/API8/API10 | outbound destination allowlists, hardened HTTP/TLS/CORS/headers, signed webhooks, provider timeouts/circuit breakers, no unsafe redirect or arbitrary fetch |
| OWASP API9 | OpenAPI plus executable route catalog, named owner, inventory drift tests, retirement/version policy |
| HTTP | RFC 9110 semantics, RFC 9111 cache separation, `Retry-After`, conditional requests where safe, RFC 9457 only in a new negotiated API version |
| Privacy | data minimization, purpose/retention classification, deletion/export workflow, encryption, access audit, regional/legal review for GDPR/PDPA-like obligations |
| Payments | tokenize/provider-host card data, never log/store sensitive authentication data, isolate payment/webhook permissions, reconcile immutable ledger evidence; assess PCI DSS scope with a qualified party |
| Supply chain | pinned/reviewed dependencies and images, SBOM and vulnerability scanning, signed provenance/releases, secret scanning and rotation |
| Operations | OpenTelemetry/W3C trace context, SLO/error-budget alerts, runbooks, backups plus restore drills, zone/dependency failure tests |

This matrix is an engineering baseline, not a claim of certification or universal legal compliance. Product geography, data category, payment integration, and customers determine which additional controls and independent assessments are required.

## Standards used

- [OpenAPI 3.1.1](https://spec.openapis.org/oas/v3.1.1.html) for the machine-readable inventory. OpenAPI 3.2 is newer, but this repository stays on the mature 3.1 line until its validator and client toolchain are certified together.
- [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) and [RFC 9111](https://www.rfc-editor.org/rfc/rfc9111.html) for HTTP semantics and caching.
- [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) as the future problem-details direction; v1 retains its existing envelope.
- The active [IETF HTTPAPI RateLimit draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/) for `RateLimit` hints, with `Retry-After` as the interoperable rejection instruction. The draft is not represented as a finalized RFC.
- OWASP API Security Top 10 2023, PostgreSQL official guidance, Kubernetes autoscaling guidance, and OpenTelemetry specifications linked above.
