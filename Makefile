.PHONY: help dev dev-api dev-web build build-api build-web test test-api lint lint-api lint-web migrate docker-up docker-down

# Default target
help:
	@echo "Landing CMS — Monorepo Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev          Start all services (API + Web)"
	@echo "  make dev-api      Start Go API server only"
	@echo "  make dev-web      Start Next.js web app only"
	@echo ""
	@echo "Build:"
	@echo "  make build        Build all services"
	@echo "  make build-api    Build Go API binary"
	@echo "  make build-web    Build Next.js app"
	@echo ""
	@echo "Testing:"
	@echo "  make test         Run all tests"
	@echo "  make test-api     Run Go tests"
	@echo ""
	@echo "Linting:"
	@echo "  make lint         Lint all code"
	@echo "  make lint-api     Lint Go code"
	@echo "  make lint-web     Lint TypeScript/Next.js code"
	@echo ""
	@echo "Database:"
	@echo "  make migrate      Run database migrations"
	@echo "  make seed         Run database seed"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-up    Start all services with Docker Compose"
	@echo "  make docker-down  Stop all Docker services"

# ============================================================
# Development
# ============================================================

dev:
	@echo "Starting all services..."
	@make -j2 dev-api dev-web

dev-api:
	@echo "Starting Go API..."
	cd apps/api && go run ./cmd/server

dev-web:
	@echo "Starting Next.js..."
	cd apps/web && bun dev

# ============================================================
# Build
# ============================================================

build: build-api build-web

build-api:
	@echo "Building Go API..."
	cd apps/api && go build -o bin/server ./cmd/server

build-web:
	@echo "Building Next.js..."
	cd apps/web && bun run build

# ============================================================
# Testing
# ============================================================

test: test-api

test-api:
	@echo "Running Go tests..."
	cd apps/api && go test ./... -v -race -cover

# ============================================================
# Linting
# ============================================================

lint: lint-api lint-web

lint-api:
	@echo "Linting Go code..."
	cd apps/api && go vet ./...
	@which golangci-lint > /dev/null && cd apps/api && golangci-lint run || echo "golangci-lint not installed, skipping"

lint-web:
	@echo "Linting TypeScript..."
	cd apps/web && bun run lint && bun run typecheck

# ============================================================
# Database
# ============================================================

migrate:
	@echo "Running migrations..."
	@if [ -z "$(DATABASE_URL)" ]; then \
		echo "ERROR: DATABASE_URL is not set"; \
		exit 1; \
	fi
	psql $(DATABASE_URL) -f apps/api/migrations/001_init.sql

seed:
	@echo "Running seed..."
	@if [ -z "$(DATABASE_URL)" ]; then \
		echo "ERROR: DATABASE_URL is not set"; \
		exit 1; \
	fi
	psql $(DATABASE_URL) -f apps/api/migrations/002_seed.sql

# ============================================================
# Docker
# ============================================================

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# ============================================================
# Setup
# ============================================================

setup:
	@echo "Setting up project..."
	cp -n apps/api/.env.example apps/api/.env || true
	cp -n apps/web/.env.example apps/web/.env.local || true
	cd apps/web && bun install
	@echo "Setup complete! Edit apps/api/.env and apps/web/.env.local with your config."

# ============================================================
# Git
# ============================================================

commit:
	@echo "Running pre-commit checks..."
	cd apps/api && go vet ./... && go test ./...
	cd apps/web && bun run typecheck && bun run lint
	git add -A
	@read -p "Commit message: " msg; git commit -m "$$msg"
	git push
