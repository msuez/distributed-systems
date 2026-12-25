#!/usr/bin/env bash
# (Re)starts the AWS emulator. Its state is in memory, so Terraform's local state is reset with it.
set -euo pipefail
cd "$(dirname "$0")"
port=9297
runtime=../secrets/emulator
name=distributed-systems-aws

docker build -q -t distributed-systems/aws-emulator . >/dev/null
docker rm -f "$name" >/dev/null 2>&1 || true
rm -rf "$runtime" ../secrets/tfstate
mkdir -p "$runtime"
docker run -d --name "$name" --memory=2g --memory-swap=2g \
  -p "127.0.0.1:$port:$port" -v "$(cd "$runtime" && pwd):/home/emulator/.aws/emulator" \
  distributed-systems/aws-emulator -p "$port" >/dev/null

for _ in $(seq 60); do
  if curl -sf --cacert "$runtime/$port/ca.pem" "https://localhost:$port/__admin/health" >/dev/null 2>&1; then
    echo "AWS emulator ready on https://localhost:$port"
    exit 0
  fi
  sleep 0.5
done
echo "AWS emulator did not become ready" >&2
exit 1
