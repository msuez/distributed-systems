#!/usr/bin/env bash
# Deletes the local cluster with its data, and Gitea with its repository. This checkout is untouched.
set -euo pipefail
kind delete cluster --name distributed-systems
docker rm -f distributed-systems-gitea >/dev/null 2>&1 || true
docker volume rm distributed-systems-gitea >/dev/null 2>&1 || true
