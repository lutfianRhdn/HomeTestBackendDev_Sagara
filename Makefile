.PHONY: help build run test clean docker-up docker-down swagger

help: ## Display this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building..."
	@go build -o main cmd/api/main.go

run: ## Run the application
	@echo "Running application..."
	@go run cmd/api/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f main
	@go clean

docker-up: ## Start Docker containers
	@echo "Starting Docker containers..."
	@docker-compose up -d

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down

docker-logs: ## View Docker logs
	@docker-compose logs -f app

swagger: ## Generate Swagger documentation
	@echo "Generating Swagger docs..."
	@/go/bin/swag init -g cmd/api/main.go -o docs

install: ## Install dependencies
	@echo "Installing dependencies..."
	@go mod download

tidy: ## Tidy go.mod
	@echo "Tidying dependencies..."
	@go mod tidy
