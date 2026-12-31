#!/bin/sh
set -eu

export PGHOST="${DB_HOST:?DB_HOST must be set}"
export PGPORT="${DB_PORT:?DB_PORT must be set}"
export PGUSER="${DB_USER:?DB_USER must be set}"
export PGPASSWORD="${DB_PASS:?DB_PASS must be set}"
export PGDATABASE="${DB_NAME:?DB_NAME must be set}"
export PGSSLMODE="${DB_SSLMODE:?DB_SSLMODE must be set}"

exec goose -env=none -dir /app/migrations postgres 'application_name=skipper-migrations' up
