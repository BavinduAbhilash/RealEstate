# HTTP contracts

`openapi.yaml` is the canonical external v1 contract for all gateway routes. Every operation carries:

- a stable `operationId` and `x-route-name`;
- one owning service;
- an authentication boundary;
- a traffic class tied to gateway and capacity policy;
- an explicit idempotency decision;
- bounded body, pagination, error, request-ID, and throttling semantics.

The executable catalog is composed in `services/api-gateway/internal/api/route_catalog.go` from the named task catalogs under `internal/api/<task>/routes`. Gateway tests compare all method/path operations so a route cannot be added only in code or only in documentation.

`capacity.json` separates standalone per-route certification ceilings from the additive aggregate test. The edge and origin traffic-class mixes each sum to 100%, while runtime timeouts/body bounds are checked against the class contract.

Internal services may expose health and task-specific endpoints, but clients must use the gateway paths in this contract. Direct service aliases are compatibility-only and are not a second public API.
