param(
    [string]$DatabaseURL = $env:ROOT_DATABASE_URL,
    [int]$Steps = 0
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($DatabaseURL)) {
    $DatabaseURL = "postgres://realestate:realestate@localhost:5432/postgres?sslmode=disable"
}

go run ./cmd/migrate `
    -command up `
    -dir migrations `
    -database-url $DatabaseURL `
    -steps $Steps

Write-Host "Root migrations applied."
