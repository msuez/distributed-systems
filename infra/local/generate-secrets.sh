#!/usr/bin/env bash
# Creates the local secret values. Later runs add only missing keys and never change a value,
# so databases stay reachable.
set -euo pipefail
cd "$(dirname "$0")"
file=secrets/values.json
umask 077
mkdir -p secrets
tmp=$(mktemp secrets/.values.XXXXXX)
key=$(mktemp secrets/.jwt.XXXXXX)
trap 'rm -f "$tmp" "$key"' EXIT

current=/dev/null
if [[ -f "$file" ]]; then
  chmod 600 "$file"
  current=$file
fi

./generate-jwt-key.sh > "$key"

# New values reach jq through the environment and a file, never through process arguments.
NEW_DB=$(openssl rand -hex 24) NEW_IDEMPOTENCY=$(openssl rand -hex 32) \
  jq -s --rawfile jwt "$key" '
    (.[0] // {}) as $old
    | ($old["local/postgres"].POSTGRES_PASSWORD // $ENV.NEW_DB) as $db
    | {
        "local/postgres": { POSTGRES_PASSWORD: $db },
        "local/auth-service": {
          AUTH_DATABASE_URL: "postgres://auth:\($db)@postgres.data.svc.cluster.local:5432/auth?sslmode=disable",
          IDEMPOTENCY_SECRET: $ENV.NEW_IDEMPOTENCY,
          JWT_PRIVATE_KEY: $jwt
        }
      } * $old
  ' "$current" > "$tmp"

# A complete file is left untouched. The rename is atomic: readers see the old file or the new one.
if ! jq -e -n --slurpfile old "$current" --slurpfile new "$tmp" '$old == $new' >/dev/null; then
  mv "$tmp" "$file"
fi
