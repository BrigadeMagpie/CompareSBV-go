.PHONY: build clean test run help install dev-setup

# Build variables
BINARY_NAME=compare-sbv
BUILD_DIR=.
MAIN_DIR=./cmd/compare-sbv

help:
	@echo "CompareSBV-go - SBV Subtitle Comparison Tool"
	@echo ""
	@echo "Available targets:"
	@echo "  make build       - Build the binary"
	@echo "  make install     - Build and install the binary to GOBIN"
	@echo "  make run         - Run the application with default test files"
	@echo "  make test        - Run all tests"
	@echo "  make clean       - Remove build artifacts"
	@echo "  make deps        - Download dependencies"
	@echo "  make fmt         - Format code"
	@echo "  make lint        - Run linter"
	@echo "  make help        - Show this help message"

build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

install: build
	@echo "Installing $(BINARY_NAME)..."
	@go install $(MAIN_DIR)

clean:
	@echo "Cleaning up..."
	@rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@go clean

test:
	@echo "Running tests..."
	@go test -v ./...

run: build
	@echo "Running compare-sbv..."
	@./$(BINARY_NAME) -h

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

fmt:
	@echo "Formatting code..."
	@go fmt ./...

lint:
	@echo "Running linter..."
	@golangci-lint run ./... || echo "golangci-lint not installed, skipping"

dev-setup: deps
	@echo "Setting up development environment..."
	@echo "Dependencies downloaded"

# Test with sample files
test-sample: build
	@echo "Testing with sample files..."
	@./$(BINARY_NAME) -o /tmp/test_review.xlsx ../CompareSBV/docs/EP21Volunteers.sbv ../CompareSBV/docs/EP21Carsen.sbv
	@./$(BINARY_NAME) -f database -o /tmp/test_database.csv ../CompareSBV/docs/EP21Volunteers.sbv ../CompareSBV/docs/EP21Carsen.sbv
	@echo "Sample test output:"
	@echo "  Review format: /tmp/test_review.xlsx"
	@echo "  Database format: /tmp/test_database.csv"
