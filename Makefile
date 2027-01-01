.DEFAULT_GOAL := check

.PHONY: setup run fmt vet lint test test-integration check
.PHONY: db-up db-down db-shell db-version
.PHONY: keycloak-db-setup
.PHONY: infra-up infra-down
.PHONY: migrate-up migrate-down migrate-status
.PHONY: sqlc
.PHONY: seed dev-up
.PHONY: openapi

setup:
	git config --local core.hooksPath .githooks
	test -f .env || cp .env.example .env
	mkdir -p backend/sql/migrations
	cd backend && go mod download

run:
	cd backend && go run ./cmd/api

fmt:
	cd backend && go tool -modfile=golangci-lint.mod golangci-lint fmt ./...

vet:
	cd backend && go vet ./...

lint:
	cd backend && go tool -modfile=golangci-lint.mod golangci-lint run --build-tags=integration ./...

test:
	cd backend && go test ./...

test-integration:
	cd backend && go test -tags=integration -count=1 ./...

check: lint test

db-up:
	docker compose up -d --wait postgres

db-down:
	docker compose stop postgres

db-shell:
	docker compose exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

db-version:
	cd backend && go tool goose version

keycloak-db-setup: db-up
	docker compose exec -T postgres sh -c \
		'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' \
		< deploy/postgres/002-keycloak.sql

infra-up: keycloak-db-setup
	docker compose up -d --wait keycloak
	docker compose exec -T keycloak bash < scripts/seed-keycloak.sh

infra-down:
	docker compose stop keycloak postgres

migrate-up:
	cd backend && go tool goose up

migrate-down:
	cd backend && go tool goose down

migrate-status:
	cd backend && go tool goose status

sqlc:
	cd backend && go tool -modfile=sqlc.mod sqlc generate

seed:
	@sub=$$(docker compose exec -T keycloak bash -s -- --print-id \
		< scripts/seed-keycloak.sh) && \
	docker compose exec -T -e KEYCLOAK_SUB="$$sub" postgres sh -c \
		'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' \
		< scripts/seed-employees.sql

dev-up:
	$(MAKE) infra-up
	$(MAKE) migrate-up
	$(MAKE) seed

openapi:
	cd backend && go tool -modfile=oapi-codegen.mod oapi-codegen \
		-config internal/api/oapi-codegen.yaml \
		../api/openapi.yaml
