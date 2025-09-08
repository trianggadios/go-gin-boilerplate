# Go Gin Boilerplate Makefile
# Variables
APP_NAME := gin-boilerplate-api
MAIN_PATH := ./cmd/go-gin-boilerplate
BIN_DIR := ./bin
CONFIG_PATH := ./configs
MIGRATION_PATH := ./database/migration

# Database configuration
DB_HOST := localhost
DB_PORT := 5432
DB_USER := postgres
DB_PASSWORD := postgres
DB_NAME := gin-boilerplate
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

# Docker
DOCKER_IMAGE := $(APP_NAME)
DOCKER_TAG := latest

# Colors for output removed

.PHONY: help build run clean test coverage lint vet fmt deps docker-build docker-run migrate-up migrate-down migrate-create migrate-status dev

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "%-20s %s\n", $$1, $$2}'

# Development
dev: ## Run the application in development mode
	@echo "Starting development server..."
	@air -c .air.toml || go run $(MAIN_PATH)/main.go

run: ## Run the application
	@echo "Running application..."
	@go run $(MAIN_PATH)/main.go

build: ## Build the application
	@echo "Building application..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PATH)/main.go
	@echo "Build completed: $(BIN_DIR)/$(APP_NAME)"

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -rf $(BIN_DIR)
	@go clean
	@echo "Clean completed"

# Testing
test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -cover ./...
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	@go test -v -short ./...

benchmark: ## Run benchmarks
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Code Quality
lint: ## Run golangci-lint
	@echo "Running linter..."
	@golangci-lint run

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

fmt-check: ## Check if code is formatted
	@echo "Checking code format..."
	@test -z "$$(go fmt ./...)"

# Dependencies
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download

deps-update: ## Update dependencies
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

deps-verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	@go mod verify

tidy: ## Tidy dependencies
	@echo "Tidying dependencies..."
	@go mod tidy

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	@docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-compose-up: ## Start services with docker-compose
	@echo "Starting services with docker-compose..."
	@docker-compose up -d

docker-compose-down: ## Stop services with docker-compose
	@echo "Stopping services with docker-compose..."
	@docker-compose down

# Database
db-create: ## Create database
	@echo "Creating database..."
	@createdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME)

db-drop: ## Drop database
	@echo "Dropping database..."
	@dropdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME)

db-reset: db-drop db-create migrate-up ## Reset database (drop, create, migrate)
	@echo "Database reset completed"

# Migrations
migrate-install: ## Install golang-migrate tool
	@echo "Installing golang-migrate..."
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up: ## Run database migrations
	@echo "Running database migrations..."
	@migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" up

migrate-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" down 1

migrate-down-all: ## Rollback all migrations
	@echo "Rolling back all migrations..."
	@migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" down

migrate-status: ## Check migration status
	@echo "Checking migration status..."
	@migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" version

migrate-create: ## Create new migration file (usage: make migrate-create name=migration_name)
	@if [ -z "$(name)" ]; then \
		echo "Error: Please provide migration name. Usage: make migrate-create name=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir $(MIGRATION_PATH) -seq $(name)

migrate-force: ## Force migration version (usage: make migrate-force version=N)
	@if [ -z "$(version)" ]; then \
		echo "Error: Please provide version. Usage: make migrate-force version=N"; \
		exit 1; \
	fi
	@echo "Forcing migration version to: $(version)"
	@migrate -path $(MIGRATION_PATH) -database "$(DB_URL)" force $(version)

# Local Development Setup
setup: deps migrate-install swagger-install ## Setup development environment
	@echo "Setting up development environment..."
	@cp $(CONFIG_PATH)/config.yml.example $(CONFIG_PATH)/config.yml
	@make swagger-generate
	@echo "Development environment setup completed"
	@echo "Please update $(CONFIG_PATH)/config.yml with your database credentials"
	@echo "Swagger documentation available at: http://localhost:8080/swagger/index.html"

# Quality Assurance
qa: fmt vet lint test ## Run all quality assurance checks
	@echo "All quality checks completed"

# Production
build-prod: ## Build for production
	@echo "Building for production..."
	@mkdir -p $(BIN_DIR)
	@CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PATH)/main.go
	@echo "Production build completed"

# Utilities
logs: ## View application logs (if using docker-compose)
	@docker-compose logs -f api

ps: ## Show running containers
	@docker-compose ps

# Installation helpers
install-tools: migrate-install swagger-install ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/air-verse/air@latest
	@echo "Development tools installed"

# Health check
health: ## Check if application is running
	@echo "Checking application health..."
	@curl -f http://localhost:8080/health || echo "Application is not responding"

# Generate mocks (if using mockery)
generate-mocks: ## Generate mocks for testing
	@echo "Generating mocks..."
	@go generate ./...

# Swagger Documentation
swagger-install: ## Install Swagger tools
	@echo "Installing Swagger tools..."
	@go install github.com/swaggo/swag/cmd/swag@latest

swagger-generate: ## Generate Swagger documentation
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/api/main.go -o ./docs

swagger-serve: ## Serve Swagger documentation locally
	@echo "Serving Swagger documentation..."
	@echo "Swagger UI will be available at: http://localhost:8080/swagger/index.html"
	@make run

swagger-clean: ## Clean generated Swagger files
	@echo "Cleaning Swagger documentation..."
	@rm -rf docs/docs.go docs/swagger.json docs/swagger.yaml

# Security scan
security: ## Run security scan
	@echo "Running security scan..."
	@gosec ./...

# Load test (if you have k6 installed)
load-test: ## Run load tests
	@echo "Running load tests..."
	@k6 run loadtest.js

# Database seeding
seed: ## Run database seeders
	@echo "Seeding database..."
	@go run $(MAIN_PATH)/seed.go