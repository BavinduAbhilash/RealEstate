# Load tests

`gateway-smoke.js` is the safe starting point for the public-read SLO. It defaults to 10 RPS and must not be pointed at production without an approved test window.

```powershell
$env:BASE_URL = "http://127.0.0.1:8080"
$env:TARGET_RPS = "10"
$env:DURATION = "5m"
k6 run tests/load/gateway-smoke.js
```

The 50,000 edge / 10,000 origin design gate requires distributed load generators in an isolated production-like environment. Build route-class scenarios from `contracts/http/capacity.json`; use seeded owners/admins and provider mocks, unique idempotency keys, bounded cleanup, and independent database/queue telemetry. Follow the staged gates in `docs/api-traffic-blueprint.md` instead of jumping from smoke directly to peak.
