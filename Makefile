# Build variables
BIN_DIR=bin
CMD_DIR=cmd
SERVER_BIN=$(BIN_DIR)/server
CLIENT_BIN=$(BIN_DIR)/client
MIGRATIONS_DIR=internal/adaptor/database/postgresql/migrations

VERSION?=1.0.0
BUILD_DATE?=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

DB_HOST=localhost
DB_PORT=5432
DB_NAME=gophkeeper
DB_USER=postgres
DB_PASSWORD=password
DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

SERVER_HOST=localhost
SERVER_PORT=8080
SERVER_ADDRESS=$(SERVER_HOST):$(SERVER_PORT)

.PHONY: build
build: deps build-server build-client

.PHONY: build-server
build-server:
	@echo "Building server..."
	@mkdir -p $(BIN_DIR)
	$(GO_BUILD) $(GO_LDFLAGS) -o $(SERVER_BIN) ./$(CMD_DIR)/server

.PHONY: build-client
build-client: ## Build client binary
	@echo "Building client..."
	@mkdir -p $(BIN_DIR)
	go build -o $(CLIENT_BIN) ./$(CMD_DIR)/client

.PHONY: build-linux
build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/server-linux ./$(CMD_DIR)/server
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/client-linux ./$(CMD_DIR)/client

.PHONY: build-windows
build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/server.exe ./$(CMD_DIR)/server
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/client.exe ./$(CMD_DIR)/client

.PHONY: build-darwin
build-darwin: ## Build for macOS
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/server-darwin ./$(CMD_DIR)/server
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/client-darwin ./$(CMD_DIR)/client

.PHONY: build-all
build-all: build-linux build-windows build-darwin

.PHONY: run-server
run-server:
	@echo "Starting server..."
	SERVER_ADDRESS=$(SERVER_ADDRESS) \
	DATABASE_URL=$(DB_URL) \
	JWT_SECRET=secret-key \
	$(GO_RUN) ./$(CMD_DIR)/server

.PHONY: run-client
run-client:
	@echo "Starting client..."
	$(GO_RUN) ./$(CMD_DIR)/client

.PHONY: dev
dev: deps migrate-up run-server

.PHONY: db-start
db-start:
	@echo "Starting PostgreSQL database..."
	docker run --name gophkeeper-db -p $(DB_PORT):5432 \
		-e POSTGRES_DB=$(DB_NAME) \
		-e POSTGRES_USER=$(DB_USER) \
		-e POSTGRES_PASSWORD=$(DB_PASSWORD) \
		-d postgres:15-alpine

.PHONY: db-stop
db-stop:
	@echo "Stopping PostgreSQL database..."
	docker stop gophkeeper-db || true
	docker rm gophkeeper-db || true

.PHONY: db-restart
db-restart: db-stop db-start

.PHONY: db-shell
db-shell:
	psql $(DB_URL)

.PHONY: migrate-up
migrate-up:
	@echo "Running database migrations..."
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) up

.PHONY: migrate-down
migrate-down:
	@echo "Rolling back database migrations..."
	migrate -database "$(DB_URL)" -path $(MIGRATIONS_DIR) down
