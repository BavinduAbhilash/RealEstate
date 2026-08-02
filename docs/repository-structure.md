# Repository structure

```text
cmd/migrate/                         # checksum-locked migration runner
contracts/http/
  openapi.yaml                       # canonical external operations
  capacity.json                      # route policy and capacity envelope
migrations/                          # paired canonical deployment stream
packages/go-common/
  database/                          # bounded PostgreSQL pool configuration
  httpservice/                       # bounded servers and common middleware
  migrations/                        # discovery, lock, ledger, up/down engine
services/<service>/
  cmd/<service>/main.go              # dependency composition only
  internal/
    api/<named-task>/
      dto/                            # allowlisted request/response contracts
      handlers/                       # HTTP transport adapter
      routes/                         # route registration/policy
    logic/<use-case>/
      models.go                       # domain commands/results
      ports.go                        # persistence/provider boundaries
      service.go                      # authorization and business rules
    logic/workers/                    # async use cases where applicable
    db/
      pool/                           # optional connection construction
      transactions/                   # optional unit-of-work adapter
      queries/<area>/                 # PostgreSQL implementation of logic ports
      adapters/<provider>/            # optional replaceable non-SQL adapter
tests/
  architecture/                      # api -> logic -> db layout contract
  load/                              # safe capacity-certification entrypoint
docs/
  api.md
  api-traffic-blueprint.md            # future API, traffic and security blueprint
  database.md
```

The gateway uses the same pattern. Its seven named API tasks compose one executable route catalog under `services/api-gateway/internal/api`; `logic/gateway` owns use cases and ports, and `db/memory` is the replaceable local adapter. Every database-backed domain service has task-specific `dto`, `handlers`, and `routes` packages plus separate logic and DB packages.

The only transport-owned exceptions are operational health endpoints. Liveness must remain independent of PostgreSQL and other dependencies; readiness may run bounded probes. All business endpoints follow `api -> logic -> db`. API code cannot import database implementations or `database/sql`, and the architecture test rejects legacy production packages named `httpapi`, `repository`, `routes`, or `worker` at the service root.

`services/*/migrations/0001_init.sql` are legacy extraction snapshots and are not the deployed source. The canonical stream is `migrations/*.up.sql` with paired down files; see [the migration contract](../migrations/README.md). Never edit an applied migration because the runner verifies its checksum.

Handlers decode and validate wire DTOs, invoke one logic capability, and translate typed errors. Logic enforces ownership and transaction/business rules through explicit ports. DB adapters own SQL and scanning. Async workers call logic and use durable outbox/inbox semantics. Cross-service synchronous calls and events use explicit contracts rather than importing another service's `internal` package.
