param(
    [string]$DatabaseURL = $env:ROOT_DATABASE_URL,
    [int]$Steps = 1,
    [switch]$All
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($DatabaseURL)) {
    $DatabaseURL = "postgres://realestate:realestate@localhost:5432/postgres?sslmode=disable"
}
if ($All) {
    $Steps = 0
}

$migrationArguments = @(
    "run", "./cmd/migrate",
    "-command", "down",
    "-dir", "migrations",
    "-database-url", $DatabaseURL,
    "-steps", $Steps
)
if ($All) {
    $migrationArguments += "-all"
}
go @migrationArguments

Write-Host "Root migrations reverted."
