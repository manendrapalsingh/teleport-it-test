.PHONY: help build run test test-unit test-integration test-coverage clean docker-build docker-up docker-down docker-logs install-deps lint fmt vet

# Variables
APP_NAME=teleport-it
BINARY_NAME=server
DOCKER_COMPOSE=docker compose
GO=go
GOFMT=gofmt
GOLINT=golangci-lint

# Default target
.DEFAULT_GOAL := help

help: ## Display this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-deps: ## Install Go dependencies
	$(GO) mod download
	$(GO) mod verify

build: ## Build the application
	$(GO) build -o $(BINARY_NAME) ./cmd/server

run: ## Run the application locally
	$(GO) run ./cmd/server

test: ## Run all tests
	$(GO) test ./... -v

test-unit: ## Run unit tests only
	$(GO) test ./... -v -short

test-integration: ## Run integration tests (requires service to be running)
	$(GO) test -v -tags=integration -timeout 60s ./test/...

test-coverage: ## Generate test coverage report
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-coverage-text: ## Show test coverage in text format
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out

docker-build: ## Build Docker image
	$(DOCKER_COMPOSE) build

docker-up: ## Start services with Docker Compose
	$(DOCKER_COMPOSE) up -d

docker-up-build: ## Build and start services with Docker Compose
	$(DOCKER_COMPOSE) up --build -d

docker-down: ## Stop and remove Docker containers
	$(DOCKER_COMPOSE) down

docker-logs: ## View Docker logs
	$(DOCKER_COMPOSE) logs -f

docker-restart: ## Restart Docker containers
	$(DOCKER_COMPOSE) restart

clean: ## Clean build artifacts and test files
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -f test.test
	find . -type f -name "*.test" -delete

fmt: ## Format Go code
	$(GOFMT) -w .

vet: ## Run go vet
	$(GO) vet ./...

lint: ## Run linter (requires golangci-lint)
	@if command -v $(GOLINT) > /dev/null; then \
		$(GOLINT) run ./...; \
	else \
		echo "golangci-lint not found. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

check: fmt vet ## Run formatting and vet checks

all: clean install-deps build test ## Clean, install deps, build, and test
