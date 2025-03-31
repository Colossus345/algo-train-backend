.PHONY: generate build run test clean

# Default target when you run 'make' without any arguments
all: generate build

# Generate GraphQL code
generate:
	@echo "Generating GraphQL code..."
	go run github.com/99designs/gqlgen generate

# Build the application
build:
	@echo "Building application..."
	go build -o bin/server ./cmd/server

# Run the application
run:
	@echo "Starting application..."
	go run ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f internal/graph/generated/*
	rm -f internal/graph/model/*

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download

# Install development tools
dev-tools:
	@echo "Installing development tools..."
	go install github.com/99designs/gqlgen@latest

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	# Install golangci-lint if not installed
	if ! command -v golangci-lint &> /dev/null; then \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.54.2; \
	fi
	golangci-lint run

# Run with hot reload using air
watch:
	@echo "Starting with hot reload..."
	if ! command -v air &> /dev/null; then \
		go install github.com/cosmtrek/air@latest; \
	fi
	air

# Generate mocks for testing
mocks:
	@echo "Generating mocks..."
	if ! command -v mockgen &> /dev/null; then \
		go install go.uber.org/mock/mockgen@latest; \
	fi
	# Add mock generation commands here

# Help command to show available targets
help:
	@echo "Available targets:"
	@echo "  all       - Generate code and build the application (default)"
	@echo "  generate  - Generate GraphQL code"
	@echo "  build     - Build the application"
	@echo "  run       - Run the application"
	@echo "  test      - Run tests"
	@echo "  clean     - Remove build artifacts"
	@echo "  deps      - Install dependencies"
	@echo "  dev-tools - Install development tools"
	@echo "  fmt       - Format code"
	@echo "  lint      - Lint code"
	@echo "  watch     - Run with hot reload using air"
	@echo "  mocks     - Generate mocks for testing"
	@echo "  help      - Show this help message"
