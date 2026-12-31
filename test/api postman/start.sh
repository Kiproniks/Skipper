#!/usr/bin/env bash
set -Eeuo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_dir="$(cd -- "$script_dir/../.." && pwd)"
compose_file="$repo_dir/deployment/docker-compose.yml"
dictionary_seed="$repo_dir/docs/sql/seed_industries_with_skills.sql"
account_seed="$script_dir/seed_test_accounts.sql"
runner_seed="$script_dir/seed_runner_fixtures.sql"

cd -- "$repo_dir"
docker info >/dev/null

docker compose -f "$compose_file" build skipper_backend

docker compose -f "$compose_file" down --volumes

docker compose -f "$compose_file" up -d --wait --wait-timeout 90 postgres

docker compose -f "$compose_file" run --rm --no-deps --entrypoint /app/migrate skipper_backend

docker compose -f "$compose_file" exec -T postgres sh -c \
    'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
    < "$dictionary_seed"

docker compose -f "$compose_file" exec -T postgres sh -c \
    'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
    < "$account_seed"

docker compose -f "$compose_file" exec -T postgres sh -c \
    'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
    < "$runner_seed"

docker compose -f "$compose_file" up -d --no-deps --wait --wait-timeout 120 skipper_backend
