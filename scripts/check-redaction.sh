#!/usr/bin/env bash
# Sends a span and a metric full of fake secrets to the local Collector and checks what comes out.
# Needs `make observability`.
set -euo pipefail
collector=http://127.0.0.1:54318
jaeger=http://127.0.0.1:56686
metrics=http://127.0.0.1:58889/metrics
trace=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
token=$(printf 'A%.0s' {1..43})
jwt=eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJmYWtlIn0.c2lnbmF0dXJl
email=someone@example.com
password=fake-hunter2
now=$(date +%s)000000000
secrets="/auth/recovery/$token token=$token $jwt $email /reset?code=$token"
secrets+=" /settings/password/$token /auth%2Frecovery%2F$token /AUTH/RECOVERY//$token rescue_token: $token"
secrets+=" password: $password { newPassword: '$password' } {\\\"password\\\":\\\"$password\\\"} next=token%3D$token"

attribute() { printf '{"key":"%s","value":{"stringValue":"%s"}}' "$1" "$2"; }
body=$(cat <<JSON
{"resourceSpans":[{"resource":{"attributes":[$(attribute service.name redaction-check),$(attribute note "$secrets")]},
"scopeSpans":[{"spans":[{"traceId":"$trace","spanId":"${trace:0:16}","name":"GET $secrets","kind":2,"traceState":"note=$password",
"startTimeUnixNano":"$now","endTimeUnixNano":"$now",
"attributes":[{"key":"list","value":{"arrayValue":{"values":[{"stringValue":"$secrets"}]}}},$(attribute http.target "/settings/password?token=$token"),$(attribute note "$secrets"),
$(attribute user.email "$email"),$(attribute db.statement "SELECT * FROM users WHERE id = ? AND a = ?")],
"events":[{"timeUnixNano":"$now","name":"$secrets","attributes":[$(attribute exception.message "$secrets")]}],
"status":{"code":2,"message":"$secrets"}}]}]}]}
JSON
)

send() { curl -sSf --retry 10 --retry-all-errors -o /dev/null -H 'Content-Type: application/json' -d "$2" "$collector/v1/$1"; }
send traces "$body"
send metrics '{"resourceMetrics":[{"scopeMetrics":[{"metrics":[{"name":"redaction.check","gauge":{"dataPoints":[
{"timeUnixNano":"'"$now"'","asInt":"1","attributes":['"$(attribute note "$secrets")"']}]}}]}]}]}'

found=""
for _ in {1..30}; do
  found=$(curl -sf "$jaeger/api/traces/$trace" || true)
  [[ "$found" == *redaction-check* ]] && break
  sleep 1
done
[[ "$found" == *redaction-check* ]] || { echo "The span never reached Jaeger" >&2; exit 1; }
exposed=""
for _ in {1..10}; do
  exposed=$(curl -sf "$metrics" | grep '^redaction_check' || true)
  [[ -n "$exposed" ]] && break
  sleep 1
done
[[ -n "$exposed" ]] || { echo "The metric never reached the Prometheus endpoint" >&2; exit 1; }
found+=$exposed
for secret in "$token" "$jwt" "$email" "$password"; do
  if [[ "$found" == *"$secret"* ]]; then echo "A secret got through: ${secret:0:12}..." >&2; exit 1; fi
done
[[ "$found" == *"id = ? AND a = ?"* ]] || { echo "SQL placeholders were rewritten" >&2; exit 1; }
echo "Redaction holds: no token, password, JWT or email in Jaeger or in the metrics"
