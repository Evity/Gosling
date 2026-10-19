.PHONY: all build test lint clean run docker docker-app-up frontend-build frontend-dev learning-up learning-down help

# Variables
APP_NAME := gosling
GOSLING_PORT ?= 8080
MAIN_PATH := ./cmd/main.go
BIN_DIR := bin
COVERAGE_FILE := coverage.out

# Go commands
GO := go
GOTEST := $(GO) test
GOBUILD := $(GO) build
GOMOD := $(GO) mod

# Default target
all: lint test build

## build: Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -ldflags="-s -w" -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PATH)

## run: Run the application
run:
	$(GO) run $(MAIN_PATH)

## frontend-build: Install and build the learning workspace UI
frontend-build:
	cd web/frontend && npm ci --no-bin-links && npm run build

## frontend-dev: Start Vite (set VITE_API_TARGET for a different API port)
frontend-dev:
	cd web/frontend && npm run dev

## learning-up: Build and start the standalone learning workspace on 127.0.0.1:8081
learning-up:
	docker compose -f docker-compose.learning.yml up -d --build

## learning-down: Stop the learning workspace while keeping its persisted data
learning-down:
	docker compose -f docker-compose.learning.yml down

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=$(COVERAGE_FILE) ./...
	$(GO) tool cover -func=$(COVERAGE_FILE)

## test-coverage-html: Generate HTML coverage report
test-coverage-html: test-coverage
	$(GO) tool cover -html=$(COVERAGE_FILE) -o coverage.html
	@echo "Coverage report generated: coverage.html"

## lint: Run linter
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)
	golangci-lint run ./cmd/... ./internal/... ./pkg/...

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GO) vet ./...

## tidy: Tidy go modules
tidy:
	@echo "Tidying modules..."
	$(GOMOD) tidy

## download: Download dependencies
download:
	@echo "Downloading dependencies..."
	$(GOMOD) download

## wire: Generate wire code
wire:
	@echo "Generating wire code..."
	@which wire > /dev/null || (echo "Installing wire..." && go install github.com/google/wire/cmd/wire@latest)
	wire ./internal/infrastructure/wire/...

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f $(COVERAGE_FILE) coverage.html

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .

## docker-run: Run Docker container
docker-run:
	docker run -p 8080:8080 $(APP_NAME):latest

## docker-up: Start all services with docker-compose
docker-up:
	docker-compose up -d

## docker-app-up: Start only Gosling (set GOSLING_PORT=8081 if host port 8080 is busy)
docker-app-up:
	GOSLING_PORT=$(GOSLING_PORT) docker-compose up -d gosling

## docker-down: Stop all services
docker-down:
	docker-compose down

## docker-logs: View docker-compose logs
docker-logs:
	docker-compose logs -f

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed 's/^/ /'
