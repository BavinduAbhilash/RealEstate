param(
    [string]$DatabaseURL = $env:ROOT_DATABASE_URL
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($DatabaseURL)) {
    $DatabaseURL = "postgres://realestate:realestate@localhost:5432/postgres?sslmode=disable"
}

go run ./cmd/migrate `
    -command status `
    -dir migrations `
    -database-url $DatabaseURL
