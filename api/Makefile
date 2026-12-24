.PHONY: dev build run test generate clean

# Development server with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	air

# Build production binary
build:
	go build -o bin/omahku-api cmd/server/main.go

# Run production binary
run: build
	./bin/omahku-api

# Run tests
test:
	go test ./... -v

# Generate sqlc code from SQL queries
generate:
	sqlc generate

# Clean build artifacts
clean:
	rm -rf bin/ tmp/

# Install development tools
tools:
	go install github.com/air-verse/air@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
