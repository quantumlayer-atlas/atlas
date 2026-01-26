.PHONY: run build test clean lint fmt openapi-gen openapi-validate docker-build docker-up docker-down docker-logs docker-restart ai-on ai-off ai-status azure-verify azure-update

# Default target
all: build

# Run the server (loads .env if present)
run:
	@echo "Starting ATLAS server..."
	@if [ -f .env ]; then \
		echo "Loading .env file..."; \
		set -a && . ./.env && set +a && go run cmd/server/main.go; \
	else \
		go run cmd/server/main.go; \
	fi

# Build the binary
build:
	@echo "Building ATLAS..."
	go build -o bin/atlas cmd/server/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Linting..."
	golangci-lint run

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Generate all code (including OpenAPI)
generate: openapi-gen
	@echo "Running go generate..."
	go generate ./...

# Development mode with hot reload (requires air)
dev:
	@echo "Starting development server with hot reload..."
	@command -v air >/dev/null 2>&1 || { echo "air not found. Install with: go install github.com/cosmtrek/air@latest"; exit 1; }
	air

# =============================================================================
# OpenAPI Code Generation
# =============================================================================

# oapi-codegen binary path (installed via go install)
OAPI_CODEGEN := $(shell go env GOPATH)/bin/oapi-codegen

# Install oapi-codegen if not present
.PHONY: install-oapi-codegen
install-oapi-codegen:
	@if [ ! -f "$(OAPI_CODEGEN)" ]; then \
		echo "Installing oapi-codegen..."; \
		go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest; \
	fi

# Generate Go code from OpenAPI spec
openapi-gen: install-oapi-codegen
	@echo "Generating Go code from OpenAPI spec..."
	@mkdir -p internal/atlas/api/gen
	$(OAPI_CODEGEN) --config api/oapi-codegen.yaml api/openapi.yaml
	@echo "Generated: internal/atlas/api/gen/openapi.gen.go"

# Validate OpenAPI spec (basic syntax check)
openapi-validate: install-oapi-codegen
	@echo "Validating OpenAPI spec..."
	@$(OAPI_CODEGEN) --config api/oapi-codegen.yaml api/openapi.yaml > /dev/null && echo "OpenAPI spec is valid" || { echo "OpenAPI spec validation failed"; exit 1; }

# Check if generated code is up-to-date
openapi-check: install-oapi-codegen
	@echo "Checking if OpenAPI generated code is up-to-date..."
	@$(OAPI_CODEGEN) --package gen -generate models,chi-server,embedded-spec api/openapi.yaml > /tmp/openapi.gen.go.tmp
	@diff -q internal/atlas/api/gen/openapi.gen.go /tmp/openapi.gen.go.tmp > /dev/null && \
		echo "Generated code is up-to-date" || \
		{ echo "Generated code is OUT OF DATE. Run 'make openapi-gen' to regenerate."; exit 1; }
	@rm -f /tmp/openapi.gen.go.tmp

# =============================================================================
# AI Assist Runtime Toggle
# =============================================================================

# Enable AI Assist at runtime
ai-on:
	@echo "Enabling AI Assist..."
	@curl -s -X POST http://localhost:8080/v1/admin/ai/mode \
		-H "Content-Type: application/json" \
		-d '{"enabled": true}' | jq .
	@echo ""

# Disable AI Assist at runtime
ai-off:
	@echo "Disabling AI Assist..."
	@curl -s -X POST http://localhost:8080/v1/admin/ai/mode \
		-H "Content-Type: application/json" \
		-d '{"enabled": false}' | jq .
	@echo ""

# Check AI Assist status
ai-status:
	@curl -s http://localhost:8080/v1/admin/ai/mode | jq .

# =============================================================================
# Azure Deployment
# =============================================================================

# Verify Azure deployment (pass API host as arg or set API env var)
# Usage: make azure-verify API=your-api-host.azurecontainerapps.io
azure-verify:
	@./scripts/verify-azure.sh $(API)

# Update Azure environment variables
azure-update:
	@./scripts/update-azure-env.sh

# Deploy to Azure Container Apps
azure-deploy:
	@./deploy-azure.sh

# =============================================================================
# CI Targets
# =============================================================================

# CI target: validate, test, and build
ci: openapi-validate openapi-check test build
	@echo "CI checks passed"

# =============================================================================
# UI Targets
# =============================================================================

# Install UI dependencies
ui-install:
	@echo "Installing UI dependencies..."
	cd ui && npm install

# Run UI development server
ui:
	@echo "Starting UI development server..."
	cd ui && npm run dev

# Build UI for production
ui-build:
	@echo "Building UI for production..."
	cd ui && npm run build

# =============================================================================
# Docker Targets
# =============================================================================

.PHONY: docker-build docker-up docker-down docker-logs

# Build Docker images
docker-build:
	@echo "Building Docker images..."
	docker compose build

# Start containers
docker-up:
	@echo "Starting containers..."
	docker compose up -d
	@echo ""
	@echo "Services starting:"
	@echo "  API: http://localhost:8080"
	@echo "  UI:  http://localhost:3000"
	@echo ""
	@echo "Run 'make docker-logs' to view logs"

# Stop containers
docker-down:
	@echo "Stopping containers..."
	docker compose down

# View logs
docker-logs:
	docker compose logs -f

# Rebuild and restart
docker-restart: docker-down docker-build docker-up

# =============================================================================
# Help
# =============================================================================

# Help
help:
	@echo "Available targets:"
	@echo "  run             - Run the backend server"
	@echo "  build           - Build the binary"
	@echo "  test            - Run tests"
	@echo "  test-coverage   - Run tests with coverage report"
	@echo "  clean           - Clean build artifacts"
	@echo "  fmt             - Format code"
	@echo "  lint            - Run linter"
	@echo "  deps            - Download dependencies"
	@echo "  dev             - Run with hot reload (requires air)"
	@echo ""
	@echo "UI targets:"
	@echo "  ui-install      - Install UI dependencies"
	@echo "  ui              - Run UI development server"
	@echo "  ui-build        - Build UI for production"
	@echo ""
	@echo "AI Assist targets:"
	@echo "  ai-on           - Enable AI Assist at runtime"
	@echo "  ai-off          - Disable AI Assist at runtime"
	@echo "  ai-status       - Check AI Assist status"
	@echo ""
	@echo "Docker targets:"
	@echo "  docker-build    - Build Docker images"
	@echo "  docker-up       - Start containers"
	@echo "  docker-down     - Stop containers"
	@echo "  docker-logs     - View container logs"
	@echo "  docker-restart  - Rebuild and restart containers"
	@echo ""
	@echo "Azure targets:"
	@echo "  azure-deploy    - Deploy to Azure Container Apps"
	@echo "  azure-verify    - Verify Azure deployment (API=host)"
	@echo "  azure-update    - Update Azure environment variables"
	@echo ""
	@echo "OpenAPI targets:"
	@echo "  openapi-gen     - Generate Go code from OpenAPI spec"
	@echo "  openapi-validate - Validate OpenAPI spec syntax"
	@echo "  openapi-check   - Check if generated code is up-to-date"
	@echo ""
	@echo "CI targets:"
	@echo "  ci              - Run all CI checks (validate, test, build)"
