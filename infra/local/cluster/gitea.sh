#!/usr/bin/env bash
# Starts the local Git server that Argo CD reads. Its password is generated once and git-ignored.
set -euo pipefail
cd "$(dirname "$0")"
name=distributed-systems-gitea
secrets=../secrets
credentials=$secrets/git-credentials
port=3001

umask 077
mkdir -p "$secrets"
[[ -s "$credentials" ]] || echo "http://platform:$(openssl rand -hex 24)@localhost:$port" > "$credentials"

if ! docker container inspect "$name" >/dev/null 2>&1; then
  docker run -d --name "$name" --network kind --network-alias gitea --restart unless-stopped \
    --memory 512m -p "127.0.0.1:$port:3000" -v "$name:/data" \
    -e GITEA__security__INSTALL_LOCK=true \
    -e GITEA__server__ROOT_URL="http://localhost:$port/" \
    -e GITEA__service__DISABLE_REGISTRATION=true \
    -e GITEA__repository__ENABLE_PUSH_CREATE_USER=true \
    -e GITEA__repository__DEFAULT_PUSH_CREATE_PRIVATE=false \
    gitea/gitea:1.26 >/dev/null
fi
docker start "$name" >/dev/null

for _ in $(seq 60); do
  curl -sf "http://localhost:$port/api/healthz" >/dev/null && break
  sleep 0.5
done
curl -sf "http://localhost:$port/api/healthz" >/dev/null || { echo "Gitea did not become ready" >&2; exit 1; }

password=$(sed -E 's#.*platform:([^@]+)@.*#\1#' "$credentials")
# The password goes through stdin, so it never shows in the process list on this machine.
if docker exec -u git "$name" gitea admin user list | awk '{print $2}' | grep -qx platform; then
  command='change-password --must-change-password=false --username platform'
else
  command='create --admin --must-change-password=false --username platform --email platform@localhost.local'
fi
docker exec -i -u git "$name" sh -c "read -r p; gitea admin user $command --password \"\$p\"" \
  <<< "$password" >/dev/null
echo "Gitea ready on http://localhost:$port"
