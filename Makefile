.PHONY: help deps up down logs test fmt vet

help:
	@echo "Available commands:"
	@echo "  make up          # Start the application stack with docker-compose"
	@echo "  make down        # Shutdown the stack"
	@echo "  make logs        # Tail logs for services"
	@echo "  make test        # Run backend unit tests"
	@echo "  make fmt         # Format Go sources"
	@echo "  make vet         # Run go vet"

deps:
	cd backend && go mod tidy
	cd frontend && npm install

up:
	docker-compose up --build

down:
	docker-compose down

logs:
	docker-compose logs -f

test:
	cd backend && go test ./...

fmt:
	cd backend && gofmt -w .

vet:
	cd backend && go vet ./...
