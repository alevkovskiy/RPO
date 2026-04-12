#!/usr/bin/env sh

set -eu

# Скрипт применяет миграции goose к SQLite-базе проекта.
# Его будет удобно использовать как локально, так и внутри Docker-контейнера.

DB_PATH="${DB_PATH:-./storage/app.db}"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-./migrations}"
GOOSE_DRIVER="${GOOSE_DRIVER:-sqlite3}"

goose -dir "${MIGRATIONS_DIR}" "${GOOSE_DRIVER}" "${DB_PATH}" up
