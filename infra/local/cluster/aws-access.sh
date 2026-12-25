#!/usr/bin/env bash
# Gives External Secrets the emulator's credentials and certificate, which change on every emulator start.
set -euo pipefail
cd "$(dirname "$0")"
emulator=distributed-systems-aws
files=../secrets/emulator/9297
namespace=external-secrets
kubectl() { command kubectl --context kind-distributed-systems "$@"; }

# A stopped emulator has lost its state, and the files it left behind are stale.
running=$(docker container inspect "$emulator" --format '{{.State.Running}}' 2>/dev/null || true)
[[ "$running" == true && -f "$files/ca.pem" ]] || { echo "Run make cloud first" >&2; exit 1; }
networks=$(docker container inspect "$emulator" --format '{{json .NetworkSettings.Networks}}')
jq -e 'has("kind")' <<< "$networks" >/dev/null || docker network connect kind "$emulator"

credential() { awk -F' *= *' -v key="$1" '$1 == key { printf "%s", $2; exit }' "$files/emulator_credentials"; }
replace() { kubectl create "$@" --namespace "$namespace" --dry-run=client -o yaml | kubectl apply -f -; }

kubectl create namespace "$namespace" --dry-run=client -o yaml | kubectl apply -f -
replace configmap aws-emulator-ca --from-file=ca.pem="$files/ca.pem"
replace secret generic aws-credentials \
  --from-file=access-key-id=<(credential aws_access_key_id) \
  --from-file=secret-access-key=<(credential aws_secret_access_key)

# The certificate is read at start-up, so a running controller must restart.
if kubectl -n "$namespace" get deployment external-secrets >/dev/null 2>&1; then
  kubectl -n "$namespace" rollout restart deployment external-secrets
fi
