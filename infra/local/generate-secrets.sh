#!/usr/bin/env bash
# Creates the local secret values. Later runs add only missing keys and never change a value,
# so databases and the broker stay reachable.
set -euo pipefail
cd "$(dirname "$0")"
file=secrets/values.json
umask 077
mkdir -p secrets
tmp=$(mktemp secrets/.values.XXXXXX)
key=$(mktemp secrets/.jwt.XXXXXX)
trap 'rm -f "$tmp" "$key"' EXIT

fail() {
  echo "infra/local/$file: $1" >&2
  exit 1
}

current=/dev/null
if [[ -f "$file" ]]; then
  chmod 600 "$file"
  current=$file
  # jq's own messages can quote the input, so they are not shown.
  jq -e -s 'length == 1 and (.[0] | type == "object" and all(.[]; type == "object" and all(.[]; type == "string")))' \
    "$file" >/dev/null 2>&1 || fail "expected one JSON object of secrets with text values; nothing was changed"
fi

./generate-jwt-key.sh > "$key"

# New values reach jq through the environment and a file, never through process arguments.
NEW_POSTGRES=$(openssl rand -hex 24)
NEW_RABBITMQ=$(openssl rand -hex 24)
NEW_MYSQL_ROOT=$(openssl rand -hex 24)
NEW_MYSQL=$(openssl rand -hex 24)
NEW_IDEMPOTENCY=$(openssl rand -hex 32)
export NEW_POSTGRES NEW_RABBITMQ NEW_MYSQL_ROOT NEW_MYSQL NEW_IDEMPOTENCY

# A URL is built from its server's password: the existing one, or the new one.
jq -s --rawfile jwt "$key" '
  (.[0] // {}) as $old
  | ($old["local/postgres"].POSTGRES_PASSWORD // $ENV.NEW_POSTGRES) as $postgres
  | ($old["local/rabbitmq"].RABBITMQ_DEFAULT_PASS // $ENV.NEW_RABBITMQ) as $rabbitmq
  | ($old["local/mysql"].MYSQL_PASSWORD // $ENV.NEW_MYSQL) as $mysql
  | "amqp://ds:\($rabbitmq | @uri)@rabbitmq.data.svc.cluster.local:5672" as $amqp
  | {
      "local/postgres": { POSTGRES_PASSWORD: $postgres },
      "local/rabbitmq": { RABBITMQ_DEFAULT_PASS: $rabbitmq },
      "local/mysql": { MYSQL_ROOT_PASSWORD: $ENV.NEW_MYSQL_ROOT, MYSQL_PASSWORD: $mysql },
      "local/auth-service": {
        AUTH_DATABASE_URL: "postgres://auth:\($postgres | @uri)@postgres.data.svc.cluster.local:5432/auth?sslmode=disable",
        AMQP_URL: $amqp,
        IDEMPOTENCY_SECRET: $ENV.NEW_IDEMPOTENCY,
        JWT_PRIVATE_KEY: $jwt
      },
      "local/notification-service": {
        NOTIFICATION_DATABASE_URL: "mysql://notification:\($mysql | @uri)@mysql.data.svc.cluster.local:3306/notification",
        AMQP_URL: $amqp
      }
    } * $old
' "$current" > "$tmp"

# An existing URL whose server password is missing or different cannot be repaired here: only the
# user knows which of the two the running server accepts.
mismatch=$(jq -r '
  def check($service; $url; $server; $password):
    .[$server][$password] as $value
    | select(.[$service][$url] | (contains(":\($value)@") or contains(":\($value | @uri)@")) | not)
    | "\($service).\($url) does not contain the password in \($server).\($password)";
  check("local/auth-service"; "AUTH_DATABASE_URL"; "local/postgres"; "POSTGRES_PASSWORD"),
  check("local/auth-service"; "AMQP_URL"; "local/rabbitmq"; "RABBITMQ_DEFAULT_PASS"),
  check("local/notification-service"; "AMQP_URL"; "local/rabbitmq"; "RABBITMQ_DEFAULT_PASS"),
  check("local/notification-service"; "NOTIFICATION_DATABASE_URL"; "local/mysql"; "MYSQL_PASSWORD")
' "$tmp")
[[ -z "$mismatch" ]] || fail "a server password is missing or differs from its URL; restore it, or delete the URL to have it rebuilt; nothing was changed
$mismatch"

# A complete file is left untouched. The rename is atomic: readers see the old file or the new one.
if ! jq -e -n --slurpfile old "$current" --slurpfile new "$tmp" '$old == $new' >/dev/null; then
  mv "$tmp" "$file"
fi
