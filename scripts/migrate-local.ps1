param(
    [string]$ComposeFile = "infra/docker-compose.yml"
)

$ErrorActionPreference = "Stop"

$services = @(
    @{ Service = "user-service"; Database = "user_service" },
    @{ Service = "listing-service"; Database = "listing_service" },
    @{ Service = "media-service"; Database = "media_service" },
    @{ Service = "tour-service"; Database = "tour_service" },
    @{ Service = "reconstruction-service"; Database = "reconstruction_service" },
    @{ Service = "walking-point-service"; Database = "walking_point_service" },
    @{ Service = "ai-metadata-service"; Database = "ai_metadata_service" },
    @{ Service = "search-service"; Database = "search_service" },
    @{ Service = "lead-service"; Database = "lead_service" },
    @{ Service = "payment-service"; Database = "payment_service" },
    @{ Service = "verification-service"; Database = "verification_service" },
    @{ Service = "notification-service"; Database = "notification_service" },
    @{ Service = "admin-service"; Database = "admin_service" },
    @{ Service = "analytics-service"; Database = "analytics_service" },
    @{ Service = "document-service"; Database = "document_service" },
    @{ Service = "billing-service"; Database = "billing_service" }
)

foreach ($entry in $services) {
    $migration = Join-Path "services" $entry.Service | Join-Path -ChildPath "migrations/0001_init.sql"
    if (-not (Test-Path $migration)) {
        Write-Host "Skipping $($entry.Service): no migration file"
        continue
    }

    Write-Host "Applying $migration to $($entry.Database)"
    Get-Content -Raw -LiteralPath $migration |
        docker compose -f $ComposeFile exec -T postgres psql -v ON_ERROR_STOP=1 -U realestate -d $entry.Database
}

Write-Host "Local migrations complete."

