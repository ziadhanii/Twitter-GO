# Makefile for Twitter Go Project

# Variables
BINARY_NAME=main
BINARY_PATH=./$(BINARY_NAME)
GO_FILES=$(shell find . -name '*.go' -not -path './tmp/*')

.PHONY: all build run test clean watch docker-up docker-down migrate help

# Default target
all: help

help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application (requires MySQL running)"
	@echo "  make test           - Run tests"
	@echo "  make watch          - Live reload with air"
	@echo "  make docker-up      - Start MySQL container only"
	@echo "  make docker-down    - Stop MySQL container"
	@echo "  make migrate        - Run database migrations"
	@echo "  make clean          - Clean build artifacts"

# Build the application
build:
	@echo "🔨 Building application..."
	@go build -o $(BINARY_NAME) cmd/main.go
	@echo "✓ Build complete: $(BINARY_NAME)"

# Run the application (requires MySQL running)
run: 
	@echo "🚀 Running application..."
	@go run cmd/main.go

# Run with live reload (requires air)
watch:
	@echo "👀 Starting live reload with air..."
	@if command -v air &> /dev/null; then \
		air; \
	else \
		echo "Installing air..."; \
		go install github.com/air-verse/air@latest; \
		air; \
	fi

# Test the application
test:
	@echo "🧪 Running tests..."
	@go test ./... -v

# Database: Start MySQL container only (no app container)
docker-up:
	@echo "📦 Starting MySQL container..."
	@docker compose up -d mysql_bp
	@echo "✓ MySQL is running at localhost:3306"

# Database: Stop MySQL container
docker-down:
	@echo "🛑 Stopping MySQL container..."
	@docker compose down

# Run database migrations
migrate:
	@echo "🔄 Running migrations..."
	@powershell -ExecutionPolicy Bypass -File run-migrations.ps1

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -f $(BINARY_NAME) $(BINARY_NAME).exe
	@echo "✓ Clean complete"

# Development setup: database + app
dev: docker-up
	@echo "📝 Next steps:"
	@echo "1. Run migrations: make migrate"
	@echo "2. Start app: make run"
	@echo "3. Or use live reload: make watch"
