param(
    [string]$DatabaseURL = $env:ROOT_DATABASE_URL
)

$ErrorActionPreference = "Stop"

# The current runtime uses one PostgreSQL database with a schema owned by each
# service. This intentionally invokes the canonical root stream exactly once.
# Per-service migration snapshots remain extraction references until repositories
# stop making cross-schema reads and writes.
& "$PSScriptRoot/migrate-root-up.ps1" -DatabaseURL $DatabaseURL

