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
  cmd/<service>/<service>_application.go
  internal/
    api/<api-name>/
      <api-name>_slice.json           # exact three-layer export identity
      dto/<api-name>_requests.go
      dto/<api-name>_responses.go
      handlers/<api-name>_handlers.go
      routes/<api-name>_routes.go
    logic/<api-name>/
      <api-name>_logic.go             # API-owned use-case boundary
    logic/workers/                    # async use cases where applicable
    db/
      pool/                           # optional connection construction
      transactions/                   # optional unit-of-work adapter
      queries/<api-name>/
        <api-name>_postgres_queries.go
      adapters/<provider>/            # optional replaceable non-SQL adapter
    composition/<service>_api_slice_wiring.go
tests/
  architecture/                      # api -> logic -> db layout contract
  load/                              # safe capacity-certification entrypoint
docs/
  api.md
  api-traffic-blueprint.md            # future API, traffic and security blueprint
  database.md
```

The gateway uses the same pattern. Its seven API slices contain their real handlers rather than forwarding to central gateway handlers. Every API name has a one-to-one directory under `internal/api`, `internal/logic`, and `internal/db/queries`; every file in those directories begins with that API name. Shared packages are implementation dependencies, not substitutes for an owned layer.

The only transport-owned exceptions are operational health endpoints. Liveness must remain independent of PostgreSQL and other dependencies; readiness may run bounded probes. All business endpoints follow `api -> logic -> db`. API code cannot import database implementations or `database/sql`, and the architecture test rejects legacy production packages named `httpapi`, `repository`, `routes`, or `worker` at the service root.

No migration or SQL migration file may exist below `services/`. The only schema stream is repository-level `migrations/*.up.sql` with paired down files; see [the migration contract](../migrations/README.md). Never edit an applied migration because the runner verifies its checksum.

Handlers decode and validate wire DTOs, invoke one logic capability, and translate typed errors. Logic enforces ownership and transaction/business rules through explicit ports. DB adapters own SQL and scanning. Async workers call logic and use durable outbox/inbox semantics. Cross-service synchronous calls and events use explicit contracts rather than importing another service's `internal` package.

Export one API with `scripts/export-api-slice.ps1 -Service <service> -API <api-name> -Destination <empty-path>`. The exporter starts from the three paths declared by `<api-name>_slice.json`, computes their local Go dependency closure, and copies only the packages needed to compile that slice. It deliberately excludes the repository migration stream.

This is the repository's enforceable vertical-slice convention, not a claim that Go mandates these folder names. The official [Go module layout guidance](https://go.dev/doc/modules/layout) says filenames are arbitrary, recommends `internal` for server implementation packages, and recognizes `cmd` as a useful multi-command convention. The exact API naming rule is stricter here to make ownership, extraction, and automated review unambiguous.
