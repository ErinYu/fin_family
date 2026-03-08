.PHONY: all build run test clean docker-build docker-up docker-down

# Variables
APP_NAME=finfamily
GO_CMD=go
GOFLAGS=-mod=mod
DOCKER_COMPOSE=docker-compose

## all: runs build and run
all: build run

## build: builds the Go backend
build:
	@echo "Building backend..."
	cd backend && $(GO_CMD) build -o bin/$(APP_NAME) ./cmd/api

## run: runs the Go backend
run:
	@echo "Running backend..."
	cd backend && $(GO_CMD) run ./cmd/api/server.go

## test: runs all tests
test:
	@echo "Running tests..."
	cd backend && $(GO_CMD) test -v ./...

## clean: cleans build artifacts
clean:
	@echo "Cleaning..."
	cd backend && $(GO_CMD) clean
	rm -rf backend/bin
	flutter clean

## deps: installs dependencies
deps:
	@echo "Installing dependencies..."
	cd backend && $(GO_CMD) mod download
	cd frontend && flutter pub get

## migrate: runs database migrations
migrate:
	@echo "Running migrations..."
	@cd backend && $(GO_CMD) run ./cmd/api/server.go

## docker-build: builds Docker images
docker-build:
	@echo "Building Docker images..."
	$(DOCKER_COMPOSE) build

## docker-up: starts all services with Docker
docker-up:
	@echo "Starting Docker services..."
	$(DOCKER_COMPOSE) up -d
	$(DOCKER_COMPOSE) logs -f

## docker-down: stops Docker services
docker-down:
	@echo "Stopping Docker services..."
	$(DOCKER_COMPOSE) down

## docker-logs: shows Docker logs
docker-logs:
	$(DOCKER_COMPOSE) logs -f

## docker-restart: restarts Docker services
docker-restart: docker-down docker-up

## help: displays this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
