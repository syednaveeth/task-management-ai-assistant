.PHONY: migrate run-backend run-frontend run-mcp test-backend test-frontend test build

migrate:
	cd backend && go run ./cmd/migrate

run-backend:
	cd backend && go run ./cmd/server

run-frontend:
	cd frontend && npm run dev

run-mcp:
	cd backend && go run ./cmd/mcp

test-backend:
	cd backend && go test -v ./...

test-frontend:
	cd frontend && npm test -- --run

test: test-backend test-frontend

build:
	cd backend && go build ./...
	cd frontend && npm run build
