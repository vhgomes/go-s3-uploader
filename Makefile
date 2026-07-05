.PHONY: help dev build test lint fmt clean docker-up docker-down setup-bucket health

# Variables
BINARY_NAME=go-s3-uploader
GO=go
GOFLAGS=-v
PORT?=8080
ENV?=development

# Colors for output
CYAN=\033[36m
GREEN=\033[32m
YELLOW=\033[33m
RED=\033[31m
NC=\033[0m # No Color

## help: Display this help message
help:
	@echo "$(CYAN)╭─────────────────────────────────────────╮$(NC)"
	@echo "$(CYAN)│ go-s3-uploader - Available Commands    │$(NC)"
	@echo "$(CYAN)╰─────────────────────────────────────────╯$(NC)"
	@echo ""
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /' | awk -F' ' '{if (NF > 1) printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2; else print ""}'
	@echo ""
	@echo "$(YELLOW)Examples:$(NC)"
	@echo "  make dev                 # Run in development mode"
	@echo "  make docker-up           # Start LocalStack"
	@echo "  make setup-bucket        # Create S3 bucket"
	@echo "  make build               # Build binary"
	@echo "  make test                # Run tests"
	@echo ""

## dev: Run the application in development mode with hot reload
dev: docker-up wait-localstack
	@echo "$(GREEN)Starting development server on port $(PORT)...$(NC)"
	@export ENV=development && $(GO) run cmd/main.go

## build: Build the binary
build:
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p ./bin
	@$(GO) build $(GOFLAGS) -o ./bin/$(BINARY_NAME) ./cmd/main.go
	@echo "$(GREEN)✓ Binary created: ./bin/$(BINARY_NAME)$(NC)"

## test: Run tests
test:
	@echo "$(GREEN)Running tests...$(NC)"
	@$(GO) test -v -race -coverprofile=coverage.out ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Tests completed. Coverage report: coverage.html$(NC)"

## test-unit: Run unit tests only (no integration tests)
test-unit:
	@echo "$(GREEN)Running unit tests...$(NC)"
	@$(GO) test -v -short ./...

## lint: Run linter
lint:
	@echo "$(GREEN)Running linter...$(NC)"
	@which golangci-lint > /dev/null || (echo "$(YELLOW)Installing golangci-lint...$(NC)" && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@golangci-lint run ./...
	@echo "$(GREEN)✓ Lint check passed$(NC)"

## fmt: Format code
fmt:
	@echo "$(GREEN)Formatting code...$(NC)"
	@$(GO) fmt ./...
	@goimports -w .
	@echo "$(GREEN)✓ Code formatted$(NC)"

## clean: Remove build artifacts and temporary files
clean:
	@echo "$(GREEN)Cleaning up...$(NC)"
	@rm -rf ./bin ./coverage.* *.out
	@$(GO) clean
	@echo "$(GREEN)✓ Cleanup completed$(NC)"

## docker-up: Start LocalStack container
docker-up:
	@echo "$(GREEN)Starting LocalStack...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✓ LocalStack started$(NC)"

## docker-down: Stop and remove LocalStack container
docker-down:
	@echo "$(YELLOW)Stopping LocalStack...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✓ LocalStack stopped$(NC)"

## docker-logs: Show LocalStack logs
docker-logs:
	@docker-compose logs -f localstack

## docker-clean: Remove LocalStack volumes and data
docker-clean: docker-down
	@echo "$(YELLOW)Removing LocalStack volumes...$(NC)"
	@rm -rf ./volume
	@echo "$(GREEN)✓ Volumes removed$(NC)"

## health: Check LocalStack health
health:
	@echo "$(GREEN)Checking LocalStack health...$(NC)"
	@curl -s http://localhost:4566/health | jq . || echo "$(RED)LocalStack is not responding$(NC)"

## wait-localstack: Wait for LocalStack to be ready
wait-localstack:
	@echo "$(YELLOW)Waiting for LocalStack to be ready...$(NC)"
	@for i in {1..30}; do \
		if curl -s http://localhost:4566/health > /dev/null 2>&1; then \
			echo "$(GREEN)✓ LocalStack is ready$(NC)"; \
			exit 0; \
		fi; \
		echo "  Attempt $$i/30..."; \
		sleep 1; \
	done; \
	echo "$(RED)✗ LocalStack failed to start$(NC)"; \
	exit 1

## setup-bucket: Create S3 bucket (requires LocalStack running)
setup-bucket: wait-localstack
	@echo "$(GREEN)Setting up S3 bucket...$(NC)"
	@AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_ENDPOINT_URL=http://localhost:4566 \
		aws s3 mb s3://uploads --region us-east-1 2>/dev/null || echo "$(YELLOW)Bucket already exists or error$(NC)"
	@echo "$(GREEN)✓ Bucket setup completed$(NC)"

## deps: Download and verify dependencies
deps:
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	@$(GO) mod download
	@$(GO) mod verify
	@echo "$(GREEN)✓ Dependencies verified$(NC)"

## tidy: Tidy go.mod
tidy:
	@echo "$(GREEN)Tidying go.mod...$(NC)"
	@$(GO) mod tidy
	@echo "$(GREEN)✓ go.mod tidied$(NC)"

## run: Build and run the binary (requires: make build)
run: build
	@echo "$(GREEN)Running $(BINARY_NAME)...$(NC)"
	@export ENV=$(ENV) && ./bin/$(BINARY_NAME)

## setup: Complete setup (docker + bucket + deps)
setup: docker-up setup-bucket deps
	@echo "$(GREEN)✓ Setup completed$(NC)"
	@echo "$(YELLOW)Next steps:$(NC)"
	@echo "  1. Run: $(GREEN)make dev$(NC) to start development server"
	@echo "  2. Test with: $(GREEN)curl -X POST http://localhost:8080/api/upload$(NC)"

## all: Run all checks (fmt, lint, test, build)
all: fmt lint test build
	@echo "$(GREEN)✓ All checks passed$(NC)"

.DEFAULT_GOAL := help
