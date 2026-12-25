#!/usr/bin/env bash
# Breaks one dependency at a time under load and checks that no sign-up is lost. It uses its own
# containers and ports, apart from `make dev` and the cluster, and removes them at the end.
set -euo pipefail
cd "$(dirname "$0")/../.."
work=$(mktemp -d)
stores=(drill-postgres drill-redis drill-rabbitmq drill-mysql drill-kafka)
trap 'docker rm -fv "${stores[@]}" >/dev/null 2>&1 || true; rm -f "${work:?}/auth-service"' EXIT
image() { awk -v service="  $1:" '$0 == service { found = 1 } found && /image:/ { print $2; exit }' infra/local/compose/compose.yaml; }

password=local-only
docker rm -fv "${stores[@]}" >/dev/null 2>&1 || true
docker run -d --name drill-postgres -p 127.0.0.1:47432:5432 -e POSTGRES_USER=auth -e POSTGRES_PASSWORD=$password "$(image postgres)" >/dev/null
docker run -d --name drill-redis -p 127.0.0.1:47379:6379 "$(image redis)" redis-server --save "" >/dev/null
docker run -d --name drill-rabbitmq --hostname drill -p 127.0.0.1:47672:5672 -e RABBITMQ_DEFAULT_USER=ds \
  -e RABBITMQ_DEFAULT_PASS=$password "$(image rabbitmq)" >/dev/null
docker run -d --name drill-mysql -p 127.0.0.1:47306:3306 -e MYSQL_DATABASE=notification -e MYSQL_USER=notification \
  -e MYSQL_PASSWORD=$password -e MYSQL_ROOT_PASSWORD=$password "$(image mysql)" \
  --performance-schema=OFF --innodb-buffer-pool-size=64M >/dev/null
docker run -d --name drill-kafka -p 127.0.0.1:47092:47092 -e KAFKA_NODE_ID=1 -e KAFKA_PROCESS_ROLES=broker,controller \
  -e KAFKA_LISTENERS=PLAINTEXT://:47092,CONTROLLER://127.0.0.1:9093 -e KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://127.0.0.1:47092 \
  -e KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER -e KAFKA_CONTROLLER_QUORUM_VOTERS=1@127.0.0.1:9093 \
  -e KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT -e KAFKA_LOG_DIRS=/tmp/kafka \
  -e KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1 -e KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1 \
  -e KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1 -e KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS=0 \
  -e KAFKA_AUTO_CREATE_TOPICS_ENABLE=false "$(image kafka)" >/dev/null

export AUTH_DATABASE_URL="postgres://auth:$password@127.0.0.1:47432/auth?sslmode=disable"
export NOTIFICATION_DATABASE_URL="mysql://notification:$password@127.0.0.1:47306/notification"
export REDIS_URL=redis://127.0.0.1:47379/0 AMQP_URL="amqp://ds:$password@127.0.0.1:47672" KAFKA_BROKERS=127.0.0.1:47092
export WEB_URL=http://localhost:3000 IDEMPOTENCY_SECRET=drill JWT_PRIVATE_KEY
JWT_PRIVATE_KEY=$(infra/local/generate-jwt-key.sh)
(cd apps/auth-service && go build -o "$work/auth-service" ./cmd/auth-service)
migrate() { dbmate --no-dump-schema --wait --wait-timeout 90s --url "$1" --migrations-dir "apps/$2/migrations" up >/dev/null; }
migrate "$AUTH_DATABASE_URL" auth-service
migrate "$NOTIFICATION_DATABASE_URL" notification-service
echo "Service logs: $work"
for store in "${stores[@]}"; do
  [[ "$(docker inspect -f '{{.State.Running}}' "$store")" == true ]] || { echo "$store is not running" >&2; exit 1; }
done
node scripts/drills/drills.mjs "$work"
rm -rf "${work:?}" # The logs are only worth keeping after a failure.
