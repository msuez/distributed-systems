#!/usr/bin/env bash
# Creates the kind cluster. Does nothing when it already exists.
set -euo pipefail
cd "$(dirname "$0")"
memory=$(docker info --format '{{.MemTotal}}')
if (( memory < 12 * 1024 ** 3 )); then
  echo "Docker has $((memory / 1024 ** 3)) GiB. Raise it to 16 GB in Docker Desktop > Settings > Resources." >&2
  exit 1
fi
if kind get clusters 2>/dev/null | grep -qx distributed-systems; then
  echo "Cluster distributed-systems already exists"
  exit 0
fi
kind create cluster --config ../kind/cluster.yaml --wait 120s
