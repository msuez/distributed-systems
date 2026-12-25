#!/usr/bin/env bash
# Runs the services on the host against the compose data stores. Ctrl-C stops them all.
set -euo pipefail
cd "$(dirname "$0")/.."
trap 'kill $(jobs -p) 2>/dev/null || true; wait' EXIT INT TERM

export IDEMPOTENCY_SECRET="${IDEMPOTENCY_SECRET:-local-only}"
export KAFKA_BROKERS="${KAFKA_BROKERS:-127.0.0.1:59092}"
export WEB_URL="${WEB_URL:-http://localhost:3000}"
# A new signing key on every run: tokens from an earlier run stop working.
JWT_PRIVATE_KEY=$(infra/local/generate-jwt-key.sh)
export JWT_PRIVATE_KEY
gateway_port="${PORT:-8088}"
mkdir -p bin
(cd apps/auth-service && go build -o ../../bin/auth-service ./cmd/auth-service)

# Telemetry is off unless OTEL_EXPORTER_OTLP_ENDPOINT is set, e.g. to the `make observability` Collector.
OTEL_SERVICE_NAME=auth-service bin/auth-service &
OTEL_SERVICE_NAME=notification-service PORT=8082 node apps/notification-service/src/server.ts &
OTEL_SERVICE_NAME=api-gateway PORT="$gateway_port" node apps/api-gateway/src/server.ts &
# The web app is served over plain HTTP here, so its session cookie cannot be Secure.
OTEL_SERVICE_NAME=webapp PORT=3000 API_URL="http://localhost:$gateway_port" COOKIE_SECURE=false pnpm --filter webapp dev &
wait
