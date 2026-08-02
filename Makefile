COMPOSE ?= docker compose -f infra/docker-compose.yml

.PHONY: dev test migrate-up migrate-down migrate-status validate-migrations validate-contracts lint

dev:
	$(COMPOSE) up --build api-gateway postgres nats minio

test:
	go test ./...

migrate-up:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate-root-up.ps1

migrate-down:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate-root-down.ps1

migrate-status:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate-status.ps1

validate-migrations:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/validate-migrations.ps1

validate-contracts:
	go test ./services/api-gateway/internal/api/...
	npx --yes @redocly/cli@2.43.2 lint contracts/http/openapi.yaml
	node --check tests/load/gateway-smoke.js

lint:
	go vet ./cmd/... ./packages/... ./services/...
