.PHONY: build run test clean docker-build docker-run migrate seed

# Build the application
build:
	go build -o bin/kb-finance-test ./cmd/api

# Run the application
run:
	go run ./cmd/api

# Run tests
test:
	go test -v ./tests/...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Docker build
docker-build:
	docker-compose build

# Docker run
docker-run:
	docker-compose up -d

# Docker stop
docker-stop:
	docker-compose down

# Database migrate
migrate:
	go run ./cmd/migrate

# Seed data
seed:
	go run ./cmd/seed

# Lint code
lint:
	golangci-lint run

# Format code
fmt:
	gofmt -w .
	goimports -w .

# Generate swagger docs
swagger:
	swag init -g cmd/api/main.go -o docs

# Security scan
security:
	gosec ./...

.PHONY: generate-mocks

generate-mocks:
	# Generate mocks untuk semua interface di domain
	mockery --dir=internal/domain/repositories --name=UserRepository --output=internal/mocks --outpkg=mocks --filename=user_repository_mock.go
	mockery --dir=internal/domain/repositories --name=CustomerRepository --output=internal/mocks --outpkg=mocks --filename=customer_repository_mock.go
	mockery --dir=internal/domain/repositories --name=LimitRepository --output=internal/mocks --outpkg=mocks --filename=limit_repository_mock.go
	mockery --dir=internal/domain/repositories --name=TransactionRepository --output=internal/mocks --outpkg=mocks --filename=transaction_repository_mock.go
	mockery --dir=internal/services --name=AuthService --output=internal/mocks --outpkg=mocks --filename=auth_service_mock.go
	mockery --dir=internal/services --name=CustomerService --output=internal/mocks --outpkg=mocks --filename=customer_service_mock.go
	mockery --dir=internal/services --name=TransactionService --output=internal/mocks --outpkg=mocks --filename=transaction_service_mock.go
	mockery --dir=internal/pkg/jwt --name=JWT --output=internal/mocks --outpkg=mocks --filename=jwt_mock.go

generate-all: generate-mocks