# Deployment

## Production minimum

- CDN, WAF, bot defense, TLS policy, and coarse rate limits in front of a regional L7 load balancer.
- Stateless Go gateway/domain services on Kubernetes or a serverless container platform across at least three zones.
- Managed PostgreSQL primary, point-in-time recovery, tested failover, PgBouncer transaction pooling, and read replicas for public/search projections.
- Distributed Redis-compatible cache/quota/idempotency-hot-state store.
- Durable Pub/Sub/Kafka-class event transport; NATS JetStream remains the local substitute.
- Firebase Auth, object storage/CDN for media/tours, Firestore for non-authoritative realtime projections, and Secret Manager for all credentials.
- OpenTelemetry collector plus metrics, logs, traces, SLO burn alerts, security audit retention, and provider-spend alerts.

Gateway production configuration must fail closed:

- set `APP_ENV=production` and inject `WEBHOOK_HMAC_SECRET` from the secret manager;
- keep `TRUST_PROXY_HEADERS=false` unless the edge/load balancer overwrites forwarded headers;
- when proxy headers are enabled, set `TRUSTED_PROXY_CIDRS` to the exact direct-peer networks—never `0.0.0.0/0` or `::/0`;
- rotate provider-specific payment signature secrets independently from the gateway HMAC secret;
- replace the in-process quota state with the declared distributed backend before horizontal scaling.

## Release order

1. Validate OpenAPI/catalog/capacity and migration contracts.
2. Back up and verify restore readiness.
3. Run pending expand migrations once through `cmd/migrate` under its advisory lock.
4. Deploy backward-compatible services and warm minimum replicas/caches.
5. Run contract smoke and canary traffic; compare SLO/error-budget signals.
6. Increase traffic progressively, then run any bounded backfill.
7. Validate new constraints/switch reads only after data verification.
8. Keep contract/drop changes for a later release.

## Scaling and overload

The design target is 50,000 edge RPS, 10,000 regional origin RPS, and 100,000 concurrent edge connections with 1.5× headroom. This becomes an advertised maximum only after peak, soak, and dependency-failure tests pass in production-like infrastructure. See [api-traffic-blueprint.md](api-traffic-blueprint.md).

Gateway quotas protect fairness; concurrency gates protect each process. Autoscale on CPU plus in-flight requests and queue lag. Cap replicas from the database connection budget and provider limits. Return controlled `429` for client quota and `503` for overload rather than allowing timeout cascades.

## Required runtime signals

- Stable route-name request rate, status, p95/p99 latency, bytes, and in-flight requests.
- Rate/concurrency rejections and deadline cancellations.
- Database pool wait/open/in-use, query latency, locks, and replica lag.
- Cache hit/miss/eviction/latency, queue lag/age/retry/dead-letter, and worker duration.
- Provider latency/error/spend and payment/webhook idempotency conflicts.
- Listing publish, lead, payment, tour, verification, notification, and moderation business signals.

Do not label metrics with raw paths, user/listing IDs, request IDs, or arbitrary error strings.
