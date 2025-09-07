.PHONY: build run clean test docker-build docker-up docker-down

# Variables
PRODUCT_SERVICE = cmd/product-service
BASKET_SERVICE = cmd/basket-service
PAYMENT_SERVICE = cmd/payment-service

# Build all services
build:
	@echo "Building all services..."
	go build -o bin/product-service ./$(PRODUCT_SERVICE)
	go build -o bin/basket-service ./$(BASKET_SERVICE)
	go build -o bin/payment-service ./$(PAYMENT_SERVICE)

# Run all services locally
run-product:
	@echo "Starting Product Service..."
	PRODUCT_SERVICE_PORT=8081 go run ./$(PRODUCT_SERVICE)

run-basket:
	@echo "Starting Basket Service..."
	BASKET_SERVICE_PORT=8082 PRODUCT_SERVICE_URL=http://localhost:8081 go run ./$(BASKET_SERVICE)

run-payment:
	@echo "Starting Payment Service..."
	PAYMENT_SERVICE_PORT=8083 PRODUCT_SERVICE_URL=http://localhost:8081 BASKET_SERVICE_URL=http://localhost:8082 go run ./$(PAYMENT_SERVICE)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Docker commands
docker-build:
	@echo "Building Docker images..."
	docker-compose build

docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	@echo "Showing logs..."
	docker-compose logs -f

# Development commands
dev-deps:
	@echo "Installing development dependencies..."
	go mod tidy
	go mod download

init-keycloak:
	@echo "Initializing Keycloak..."
	@echo "Please configure Keycloak manually:"
	@echo "1. Go to http://localhost:8080"
	@echo "2. Login with admin/admin"
	@echo "3. Create realm 'microservices'"
	@echo "4. Create client 'microservices-client'"
	@echo "5. Add roles: admin, user"

# Database commands
db-migrate:
	@echo "Running database migrations..."
	go run scripts/migrate.go

# Help
help:
	@echo "Available commands:"
	@echo "  build        - Build all services"
	@echo "  run-product  - Run product service"
	@echo "  run-basket   - Run basket service"
	@echo "  run-payment  - Run payment service"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run tests"
	@echo "  docker-build - Build Docker images"
	@echo "  docker-up    - Start with Docker Compose"
	@echo "  docker-down  - Stop Docker services"
	@echo "  docker-logs  - Show Docker logs"
	@echo "  dev-deps     - Install dependencies"
	@echo "  init-keycloak- Initialize Keycloak"
	@echo "  help         - Show this help"
