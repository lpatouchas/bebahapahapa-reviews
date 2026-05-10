.PHONY: run test lint migrate-up migrate-down swag docker-up docker-up-fg docker-down smoke-test \
	web-install web-dev web-build web-test web-lint

DATABASE_URL ?= postgres://bebahapahapa:bebahapahapa@localhost:5433/bebahapahapa?sslmode=disable
JWT_SECRET   ?= dev-secret-change-me-please-32-chars-min
HTTP_ADDR    ?= :8080
LOG_LEVEL    ?= info
LOG_FORMAT   ?= text
APP_ENV      ?= development

export DATABASE_URL JWT_SECRET HTTP_ADDR LOG_LEVEL LOG_FORMAT APP_ENV

run:
	@echo "DATABASE_URL=$(DATABASE_URL)"
	@echo "HTTP_ADDR=$(HTTP_ADDR)"
	go run ./cmd/api

test:
	go test ./... -coverprofile=coverage.out -covermode=atomic

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

swag:
	swag init -g cmd/api/main.go -o docs

# Local dev: Postgres + Prometheus in the background (API and web run on the host via make run / make web-dev).
docker-up:
	docker compose up -d --build

docker-up-fg:
	docker compose up --build

docker-down:
	docker compose down

# Smoke test against a running API (signup, login, list reviews). Same as ./smokeTest; override BASE_URL if needed.
smoke-test:
	./smokeTest

# Web frontend (Vite + React) helpers; run inside ./web.
web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

web-test:
	cd web && npm test

web-lint:
	cd web && npm run lint
