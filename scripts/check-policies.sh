#!/usr/bin/env bash
# Tries allowed and forbidden connections from inside the running pods. Changes nothing.
set -euo pipefail
kc=(kubectl --context kind-distributed-systems)
failed=0

report() { # expected, actual, description
  if [[ "$1" == "$2" ]]; then echo "ok    $3: $2"; else echo "FAIL  $3: $2, expected $1"; failed=1; fi
}

# A proxy accepts every connection and only then finds out, so what counts is whether an answer arrives.
# The bytes sent are a PostgreSQL SSLRequest, an AMQP header, or nothing for MySQL, which speaks first.
probe='
const [kind, host, port, hex] = process.argv.slice(1);
const end = (answer) => { console.log(answer); process.exit(); };
setTimeout(() => end("blocked"), 4000);
if (kind === "http") fetch(`http://${host}:${port}`).then((r) => end(r.status === 403 || r.status === 503 ? "blocked" : "answers"), () => end("blocked"));
else require("net").connect(+port, host, function () { if (hex) this.write(Buffer.from(hex, "hex")); }).on("data", () => end("answers")).on("error", () => end("blocked")).on("close", () => end("blocked"));
'
from() { # workload, expected, kind, host, port or port/path, bytes
  local answer
  answer=$("${kc[@]}" -n apps exec "deploy/$1" -c "$1" -- node -e "$probe" "$3" "$4" "$5" "${6:-}") || answer="error"
  report "$2" "$answer" "$1 -> $4:$5"
}
postgres=0000000804d2162f
amqp=414d515000000901

from webapp answers http api-gateway 8080/users
from webapp blocked http auth-service 8081/.well-known/jwks.json
from webapp blocked http notification-service 8080/readyz
from webapp blocked tcp postgres.data 5432 "$postgres"
from webapp blocked tcp mysql.data 3306
from webapp blocked http 1.1.1.1 80
from api-gateway answers http auth-service 8081/.well-known/jwks.json
from api-gateway blocked http auth-service 8081/readyz
from api-gateway blocked http notification-service 8080/readyz
from api-gateway blocked tcp rabbitmq.data 5672 "$amqp"
from notification-service answers tcp mysql.data 3306
from notification-service answers tcp rabbitmq.data 5672 "$amqp"
from notification-service blocked tcp postgres.data 5432 "$postgres"
from notification-service blocked http api-gateway 8080/users

store() { # expected, host, port: from the redis pod, which is outside the mesh
  local answer=blocked
  "${kc[@]}" -n data exec deploy/redis -- timeout 3 nc -z -w 2 "$2" "$3" 2>/dev/null && answer=answers
  report "$1" "$answer" "redis -> $2:$3"
}
store answers 127.0.0.1 6379
store blocked "$("${kc[@]}" -n data get service postgres -o jsonpath='{.spec.clusterIP}')" 5432
store blocked "$("${kc[@]}" -n apps get service auth-service -o jsonpath='{.spec.clusterIP}')" 8081
store blocked 1.1.1.1 443

exit "$failed"
