$ErrorActionPreference = "Stop"

go run ./cmd/migrate -command validate -dir migrations
go test ./packages/go-common/migrations ./packages/go-common/database
