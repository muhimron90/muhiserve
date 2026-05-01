.PHONY: build run docker-build docker-run test clean

# Binary name
BINARY_NAME=muhiserve

# Build the application
build:
	go mod tidy
	go build -ldflags="-w -s" -o $(BINARY_NAME) .

# Run the application
run:
	go run main.go

# Build with race detector
build-race:
	go build -race -ldflags="-w -s" -o $(BINARY_NAME) .

# Run tests
test:
	go test -v -race -cover ./...

# Run benchmarks
bench:
	go test -bench=. -benchmem ./...

# Docker build
docker-build:
	docker build -t muhiserve:latest .

# Docker run
docker-run:
	docker run -d -p 8080:8080 -v $(PWD)/www:/app/www --name muhiserve muhiserve:latest

# Docker compose
docker-compose-up:
	docker-compose up -d

# Clean build artifacts
clean:
	go clean
	rm -f $(BINARY_NAME)

# Install dependencies
deps:
	go mod download
	go mod verify

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Complete setup
setup: deps fmt vet build
	@echo "Setup complete!"
