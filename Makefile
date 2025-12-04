.PHONY: build clean test run-client run-agent run-web migrate-up migrate-down

# Build all binaries
build:
	@echo "Building Tunna..."
	@go build -o bin/proxy-client ./cmd/proxy-client
	@go build -o bin/proxy-agent ./cmd/proxy-agent
	@go build -o bin/web-ui ./cmd/web-ui
	@echo "Build complete!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete!"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run proxy client
run-client:
	@go run ./cmd/proxy-client

# Run proxy agent
run-agent:
	@go run ./cmd/proxy-agent

# Run web UI
run-web:
	@go run ./cmd/web-ui

# Run database migrations up
migrate-up:
	@migrate -path migrations -database "mysql://user:password@tcp(localhost:3306)/tunna" up

# Run database migrations down
migrate-down:
	@migrate -path migrations -database "mysql://user:password@tcp(localhost:3306)/tunna" down

# Install dependencies
deps:
	@go mod download
	@go mod tidy

# Format code
fmt:
	@go fmt ./...

# Lint code
lint:
	@golangci-lint run

