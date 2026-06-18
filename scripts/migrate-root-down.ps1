$ErrorActionPreference = "Stop"

$composeFile = "infra/docker-compose.yml"
$migration = "migrations/000001_init.down.sql"

if (-not (Test-Path -LiteralPath $migration)) {
    throw "Migration not found: $migration"
}

Get-Content -Raw -LiteralPath $migration |
    docker compose -f $composeFile exec -T postgres psql -v ON_ERROR_STOP=1 -U realestate -d postgres

Write-Host "Root schema migration reverted."
