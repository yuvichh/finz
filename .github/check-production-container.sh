#!/usr/bin/env bash
# Production container checks: missing secrets, readiness, recreate with data and decrypt.
set -euo pipefail

IMAGE="${IMAGE:-finz-api}"
NET="finz-ci"
PG="finz-ci-pg"
API="finz-ci-api"
TOKEN="prod-ci-token-not-a-default"
SECRET="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
DBURL="postgres://finz:finz@${PG}:5432/finz?sslmode=disable"
HOST_PORT="18080"

cleanup() {
  docker rm -f "$API" "$PG" >/dev/null 2>&1 || true
  docker network rm "$NET" >/dev/null 2>&1 || true
}
trap cleanup EXIT

expect_start_failure() {
  local label="$1"
  local needle="$2"
  shift 2
  local out=""
  local status=0
  set +e
  out="$(docker run --rm --network "$NET" "$@" "$IMAGE" 2>&1)"
  status=$?
  set -e
  if [[ "$status" -eq 0 ]]; then
    echo "expected $label to fail startup" >&2
    echo "$out" >&2
    exit 1
  fi
  if ! grep -Fq "$needle" <<<"$out"; then
    echo "expected $label log to contain $needle" >&2
    echo "$out" >&2
    exit 1
  fi
}

wait_ready() {
  local url="$1"
  local i
  for i in $(seq 1 40); do
    if curl -sf "$url" >/dev/null; then
      return 0
    fi
    sleep 1
  done
  echo "timed out waiting for $url" >&2
  docker logs "$API" >&2 || true
  exit 1
}

docker network create "$NET" >/dev/null
docker run -d --name "$PG" --network "$NET" \
  -e POSTGRES_USER=finz \
  -e POSTGRES_PASSWORD=finz \
  -e POSTGRES_DB=finz \
  postgres:16-alpine >/dev/null

for i in $(seq 1 40); do
  if docker exec "$PG" pg_isready -U finz -d finz >/dev/null 2>&1; then
    break
  fi
  if [[ "$i" -eq 40 ]]; then
    echo "postgres did not become ready" >&2
    docker logs "$PG" >&2 || true
    exit 1
  fi
  sleep 1
done

expect_start_failure "missing DATABASE_URL" "DATABASE_URL is required in production" \
  -e FINZ_ENV=production \
  -e FINZ_API_TOKEN="$TOKEN" \
  -e FINZ_SECRET_KEY="$SECRET"

expect_start_failure "missing FINZ_API_TOKEN" "FINZ_API_TOKEN is required in production" \
  -e FINZ_ENV=production \
  -e DATABASE_URL="$DBURL" \
  -e FINZ_SECRET_KEY="$SECRET"

expect_start_failure "missing FINZ_SECRET_KEY" "FINZ_SECRET_KEY is required in production" \
  -e FINZ_ENV=production \
  -e DATABASE_URL="$DBURL" \
  -e FINZ_API_TOKEN="$TOKEN"

expect_start_failure "default development token" "FINZ_API_TOKEN must not be a default development token in production" \
  -e FINZ_ENV=production \
  -e DATABASE_URL="$DBURL" \
  -e FINZ_API_TOKEN=dev-local-token \
  -e FINZ_SECRET_KEY="$SECRET"

start_api() {
  docker rm -f "$API" >/dev/null 2>&1 || true
  docker run -d --name "$API" --network "$NET" \
    -p "${HOST_PORT}:18080" \
    -e FINZ_ENV=production \
    -e PORT=18080 \
    -e DATABASE_URL="$DBURL" \
    -e FINZ_API_TOKEN="$TOKEN" \
    -e FINZ_SECRET_KEY="$SECRET" \
    "$IMAGE" >/dev/null
  wait_ready "http://127.0.0.1:${HOST_PORT}/readyz"
}

start_api
curl -sf "http://127.0.0.1:${HOST_PORT}/healthz" >/dev/null

account_json="$(curl -sf -X POST "http://127.0.0.1:${HOST_PORT}/v1/accounts" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"name":"Sample Bank","type":"bank","institution":"Sample","currency":"INR","balance_minor":1234500}')"
account_id="$(python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])' <<<"$account_json")"
python3 -c 'import json,sys; body=json.load(sys.stdin); assert body["name"]=="Sample Bank" and body["balance_minor"]==1234500' <<<"$account_json"

curl -sf -X PUT "http://127.0.0.1:${HOST_PORT}/v1/brokers/zerodha/credentials" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"api_key":"fake-kite-key","api_secret":"fake-kite-secret"}' >/dev/null

login_before="$(curl -sf "http://127.0.0.1:${HOST_PORT}/v1/brokers/zerodha/login-url" \
  -H "Authorization: Bearer ${TOKEN}")"
grep -Fq "api_key=fake-kite-key" <<<"$login_before"

# Recreate the API container with the same environment and no volume.
docker rm -f "$API" >/dev/null
start_api

account_after="$(curl -sf "http://127.0.0.1:${HOST_PORT}/v1/accounts/${account_id}" \
  -H "Authorization: Bearer ${TOKEN}")"
python3 -c 'import json,sys; body=json.load(sys.stdin); assert body["name"]=="Sample Bank" and body["balance_minor"]==1234500' <<<"$account_after"

login_after="$(curl -sf "http://127.0.0.1:${HOST_PORT}/v1/brokers/zerodha/login-url" \
  -H "Authorization: Bearer ${TOKEN}")"
grep -Fq "api_key=fake-kite-key" <<<"$login_after"

echo "production container checks passed"
