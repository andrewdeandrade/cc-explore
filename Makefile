.PHONY: help build test lint format clean proto docker-build docker-up docker-down k8s-deploy k8s-clean e2e-test

# Variables
BINARY_NAME=gridtelemetry-service
DOCKER_IMAGE=gridtelemetry:latest
GO_VERSION=1.21
PROTOC_VERSION=3.21.12

help: ## Display this help message
	@echo "GridTelemetry Service - Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Development
build: ## Build the service binary
	@echo "Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) ./cmd/gridtelemetry-service

test: ## Run all tests
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v -race -short ./...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v -race -tags=integration ./...

lint: ## Run linting tools
	@echo "Running linting..."
	golangci-lint run ./...
	gitleaks detect --source . -v
	find . -name "*.sh" -type f | xargs shellcheck

format: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

# Protocol Buffers
proto: ## Generate protobuf files
	@echo "Generating protobuf files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/v1/proto/*.proto

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-up: ## Start services with Docker Compose
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down: ## Stop services with Docker Compose
	@echo "Stopping services..."
	docker-compose down -v

docker-logs: ## View Docker Compose logs
	docker-compose logs -f

# Kubernetes
k8s-deploy: ## Deploy to Kubernetes
	@echo "Deploying to Kubernetes..."
	kubectl apply -f k8s/

k8s-clean: ## Clean Kubernetes deployment
	@echo "Cleaning Kubernetes deployment..."
	kubectl delete -f k8s/

k8s-logs: ## View Kubernetes logs
	kubectl logs -l app=gridtelemetry-service -f

# End-to-End Testing
e2e-test: ## Run end-to-end tests
	@echo "Running E2E tests..."
	cd e2e && go test -v ./...

e2e-test-docker: ## Run E2E tests against Docker Compose
	@echo "Running E2E tests against Docker Compose..."
	docker-compose up -d
	sleep 10
	cd e2e && go test -v -tags=docker ./...
	docker-compose down -v

e2e-test-k8s: ## Run E2E tests against Kubernetes
	@echo "Running E2E tests against Kubernetes..."
	cd e2e && go test -v -tags=kubernetes ./...

# Utilities
clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf coverage.out coverage.html
	docker system prune -f
	go clean -testcache

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

security: ## Run security checks
	@echo "Running security checks..."
	gosec ./...
	gitleaks detect --source . -v

tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/zricethezav/gitleaks/v8@latest

# CI/CD
ci-test: ## Run CI test suite
	@echo "Running CI test suite..."
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) security
	$(MAKE) build

validate: ## Validate entire project
	@echo "Validating project..."
	$(MAKE) deps
	$(MAKE) proto
	$(MAKE) ci-test
	$(MAKE) docker-build
	$(MAKE) e2e-test-docker