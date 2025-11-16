.PHONY: help build run test seed docker-build docker-up docker-down docker-logs clean

# Default target
help:
	@echo "Available targets:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run all tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo "  make seed         - Seed the database"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-up    - Start services with Docker Compose"
	@echo "  make docker-down  - Stop Docker Compose services"
	@echo "  make docker-logs  - View Docker Compose logs"
	@echo "  make clean        - Clean build artifacts"

# Build the application
build:
	@echo "Building application..."
	go build -o main .

# Run the application
run:
	@echo "Running application..."
	go run .

# Run tests
test:
	@echo "Running tests..."
	go test ./... -v

# Run tests with coverage
test-cover:
	@echo "Running tests with coverage..."
	go test ./... -cover -coverprofile=coverage.out
	@echo "Coverage report generated: coverage.out"
	@go tool cover -html=coverage.out -o coverage.html
	@echo "HTML coverage report generated: coverage.html"

# Seed the database
seed:
	@echo "Seeding database..."
	go run . -seed

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-up:
	@echo "Starting Docker Compose services..."
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Services started. Run 'make seed' or 'docker-compose exec app go run . -seed' to seed the database."

docker-down:
	@echo "Stopping Docker Compose services..."
	docker-compose down

docker-logs:
	@echo "Viewing Docker Compose logs..."
	docker-compose logs -f

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f main
	rm -f coverage.out coverage.html
	@echo "Clean complete."

