.PHONY: run build test clean install migrate

# Run the application
run:
	go run main.go

# Build the application
build:
	go build -o bin/sp-shop-be main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Install dependencies
install:
	go mod download
	go mod tidy

# Run database migrations
migrate:
	go run main.go

# Run with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	air

# Format code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Generate swagger docs (requires swag: go install github.com/swaggo/swag/cmd/swag@latest)
swagger:
	swag init

