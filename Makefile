.PHONY: build test lint clean docker-build docker-push deploy

# Build targets
build:
	@echo "Building DGSF..."
	go build -o bin/dgsf ./cmd/server

build-all:
	@echo "Building all binaries..."
	go build -o bin/dgsf-server ./cmd/server
	go build -o bin/dgsf-client ./cmd/client
	go build -o bin/dgsf-gateway ./cmd/gateway

test:
	@echo "Running tests..."
	go test ./... -v

lint:
	@echo "Running linter..."
	golangci-lint run

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -rf coverage.txt

# Docker targets
docker-build:
	@echo "Building Docker images..."
	docker build -t dgsf-server:latest -f deployments/docker/server.Dockerfile .
	docker build -t dgsf-gateway:latest -f deployments/docker/gateway.Dockerfile .

docker-push:
	@echo "Pushing Docker images..."
	docker push your-registry/dgsf-server:latest
	docker push your-registry/dgsf-gateway:latest

# Deployment targets
deploy-dev:
	@echo "Deploying to development environment..."
	kubectl apply -f deployments/kubernetes/dev/

deploy-prod:
	@echo "Deploying to production environment..."
	kubectl apply -f deployments/kubernetes/prod/

# Code generation
proto:
	@echo "Generating protobuf files..."
	protoc --go_out=. --go-grpc_out=. ./api/proto/*.proto

# Help
help:
	@echo "Available targets:"
	@echo "  build       - Build main server"
	@echo "  build-all   - Build all binaries"
	@echo "  test        - Run tests"
	@echo "  lint        - Run linter"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-build - Build Docker images"
	@echo "  docker-push - Push Docker images"
	@echo "  deploy-dev  - Deploy to development"
	@echo "  deploy-prod - Deploy to production"
	@echo "  proto       - Generate protobuf files"