#!/usr/bin/env bash
# Creates the local secret values once. Later runs keep them, so databases stay reachable.
set -euo pipefail
cd "$(dirname "$0")"
file=secrets/values.json
[[ -f "$file" ]] && exit 0
umask 077
mkdir -p secrets
db=$(openssl rand -hex 24)
jq -n --arg db "$db" --arg idempotency "$(openssl rand -hex 32)" '{
  "local/postgres": { POSTGRES_PASSWORD: $db },
  "local/auth-service": {
    AUTH_DATABASE_URL: "postgres://auth:\($db)@postgres.data.svc.cluster.local:5432/auth?sslmode=disable",
    IDEMPOTENCY_SECRET: $idempotency
  }
}' > "$file"
