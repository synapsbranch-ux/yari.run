#!/usr/bin/env bash
# The full quality gate for yari.run, run on a developer machine before every push to main.
# The project does not use a hosted CI service (docs/DECISIONS.md, D-027), so this script is the gate.
#
# Needs the local infrastructure from `make up` (Postgres and OpenBao), migrated with `make migrate`,
# and the database roles from db/init/01-roles.sql. `make check` loads .env first.
#
# Steps: forbidden content, secret scan, Go (vet, race tests against real services, buf lint,
# generated code up to date, govulncheck), web (lint, type check, unit tests, build, audit),
# mobile type check, desktop cargo check.
#
# YARI_CHECK_SKIP: space separated step names to leave out, such as "desktop vuln". The script
# prints every skipped step at the end, so a skip is never silent.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

skip=" ${YARI_CHECK_SKIP:-} "
skipped=()
step() {
  local name=$1
  shift
  if [[ $skip == *" $name "* ]]; then
    skipped+=("$name")
    echo ">> $name: skipped (YARI_CHECK_SKIP)"
    return 0
  fi
  echo ">> $name"
  "$@"
}

# Test services default to the local compose stack (values from .env or .env.example).
export YARI_TEST_OWNER_DATABASE_URL=${YARI_TEST_OWNER_DATABASE_URL:-${MIGRATIONS_DATABASE_URL:-}}
export YARI_TEST_DATABASE_URL=${YARI_TEST_DATABASE_URL:-postgres://yari_app:${YARI_APP_PASSWORD:-change-me}@localhost:5432/yari?sslmode=disable}
export YARI_TEST_BROKER_DATABASE_URL=${YARI_TEST_BROKER_DATABASE_URL:-postgres://yari_broker:${YARI_BROKER_DB_PASSWORD:-change-me}@localhost:5432/yari?sslmode=disable}
export YARI_TEST_OPENBAO_ADDR=${YARI_TEST_OPENBAO_ADDR:-${YARI_BROKER_OPENBAO_ADDR:-}}
export YARI_TEST_OPENBAO_TOKEN=${YARI_TEST_OPENBAO_TOKEN:-${YARI_BROKER_OPENBAO_TOKEN:-}}
for v in YARI_TEST_OWNER_DATABASE_URL YARI_TEST_OPENBAO_ADDR YARI_TEST_OPENBAO_TOKEN; do
  if [ -z "${!v}" ]; then
    echo "error: $v is not set. Run 'make setup' and 'make up', or export it." >&2
    exit 2
  fi
done

forbidden() { ./scripts/check-forbidden.sh; }
secrets() { go run github.com/zricethezav/gitleaks/v8@v8.30.1 git --no-banner --redact --config .gitleaks.toml .; }
go_checks() {
  MIGRATIONS_DATABASE_URL=$YARI_TEST_OWNER_DATABASE_URL go run ./cmd/migrate
  go vet ./...
  go test -race -count=1 ./...
  go tool buf lint
}
# A hash of every generated file, so the check also works on a tree with uncommitted changes.
generated_hash() {
  find gen packages/api-client/src/gen internal/db/dbsqlc -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum
}
generated() {
  local before
  before=$(generated_hash)
  go tool buf generate
  go tool sqlc generate
  if [ "$before" != "$(generated_hash)" ]; then
    echo "error: generated code was out of date and has been regenerated. Review and commit it." >&2
    return 1
  fi
}
vuln() { go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...; }
web() {
  pnpm install --frozen-lockfile
  pnpm -r --if-present lint
  pnpm -r --if-present check
  pnpm --filter client test
  pnpm --filter client build
  pnpm audit --prod
}
mobile() { pnpm --filter mobile typecheck; }
desktop() {
  # tauri::generate_context! embeds the client build, which the web step produced.
  test -d apps/client/build || pnpm --filter client build
  (cd apps/desktop/src-tauri && cargo check --locked)
}

step forbidden forbidden
step secrets secrets
step go go_checks
step generated generated
step vuln vuln
step web web
step mobile mobile
step desktop desktop

if [ ${#skipped[@]} -gt 0 ]; then
  echo "check passed with skipped steps: ${skipped[*]}"
else
  echo "check passed"
fi
