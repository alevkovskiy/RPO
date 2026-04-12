APP_NAME=lab2
DB_PATH=./storage/app.db
GOOSE_DRIVER=sqlite3
GOOSE_MIGRATIONS_DIR=./migrations
GOOSE?=./bin/goose

.PHONY: run
run:
	go run ./cmd/server

.PHONY: goose-status
goose-status:
	$(GOOSE) -dir $(GOOSE_MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_PATH) status

.PHONY: goose-up
goose-up:
	$(GOOSE) -dir $(GOOSE_MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_PATH) up

.PHONY: goose-down
goose-down:
	$(GOOSE) -dir $(GOOSE_MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_PATH) down

.PHONY: goose-create
goose-create:
	@if [ -z "$(name)" ]; then echo "Использование: make goose-create name=create_users"; exit 1; fi
	$(GOOSE) -dir $(GOOSE_MIGRATIONS_DIR) create $(name) sql
