COMPOSE ?= docker compose -f infra/docker-compose.yml

.PHONY: dev test migrate-up migrate-down lint

dev:
	$(COMPOSE) up --build api-gateway postgres nats minio

test:
	go test ./packages/... ./services/...

migrate-up:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate-root-up.ps1

migrate-down:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/migrate-root-down.ps1

lint:
	go vet ./packages/... ./services/...
