# Scorsese developer commands. On Windows, run these from Git Bash, or use the
# underlying commands directly (see README).

MIGRATE_URL ?= postgres://scorsese_migrator:scorsese_migrator_dev@localhost:5432/scorsese?sslmode=disable

.PHONY: up down logs migrate migrate-down backend web web-build web-lint test tidy

## Infra
up:            ## start postgres, redis, minio
	docker compose up -d

down:          ## stop services
	docker compose down

logs:
	docker compose logs -f

## Database (requires golang-migrate: https://github.com/golang-migrate/migrate)
migrate:       ## apply all up migrations
	migrate -path db/migrations -database "$(MIGRATE_URL)" up

migrate-down:  ## roll back one migration
	migrate -path db/migrations -database "$(MIGRATE_URL)" down 1

## Backend (Go)
backend:       ## run the API (reads .env via your shell/dotenv)
	cd api && go run ./cmd/api

tidy:
	cd api && go mod tidy

seed:          ## populate a demo cinema (needs DATABASE_URL)
	cd api && go run ./cmd/seed

admin:         ## provision an admin (needs DATABASE_URL + ADMIN_PASSWORD); make admin EMAIL=a@b.com ROLE=super_admin
	cd api && go run ./cmd/adminctl -email "$(EMAIL)" -role "$(ROLE)"

test:          ## run Go tests (set TEST_DATABASE_URL to include integration tests)
	cd api && go test ./...

## Frontend (Next.js)
web:           ## run the dev server
	cd web && npm run dev

web-build:
	cd web && npm run build

web-lint:
	cd web && npm run lint
