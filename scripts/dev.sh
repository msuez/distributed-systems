#!/usr/bin/env bash
# Runs the services on the host against the compose data stores. Ctrl-C stops them all.
set -euo pipefail
cd "$(dirname "$0")/.."
trap 'kill $(jobs -p) 2>/dev/null || true; wait' EXIT INT TERM

export IDEMPOTENCY_SECRET="${IDEMPOTENCY_SECRET:-local-only}"
mkdir -p bin
(cd apps/auth-service && go build -o ../../bin/auth-service ./cmd/auth-service)

bin/auth-service &
PORT="${PORT:-8088}" node apps/api-gateway/src/server.ts &
wait
