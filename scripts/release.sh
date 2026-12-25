#!/usr/bin/env bash
# Builds each service, loads it into kind, records its tag and pushes to local Gitea, which Argo CD watches.
set -euo pipefail
cd "$(dirname "$0")/.."
cluster=distributed-systems
remote=http://platform@localhost:3001/platform/distributed-systems.git
credentials=$PWD/infra/local/secrets/git-credentials
shared=(platform/libs platform/contracts package.json pnpm-lock.yaml pnpm-workspace.yaml .dockerignore)

[[ -z "$(git status --porcelain)" ]] || { echo "Commit or stash your changes first" >&2; exit 1; }

gitea() { GIT_TERMINAL_PROMPT=0 git -c credential.helper= -c credential.helper="store --file=$credentials" "$@"; }

# The push must be a fast-forward. The fetch fails on the first release, when the repository does not exist.
if gitea fetch -q "$remote" main 2>/dev/null && ! git merge-base --is-ancestor FETCH_HEAD HEAD; then
  echo "This branch lacks the last deployed commit ($(git rev-parse --short FETCH_HEAD)). Merge it first." >&2
  exit 1
fi

tag_of() { # The commit that last changed the service, so unchanged services are not redeployed.
  git log -1 --format=%H -- "apps/$1" "${shared[@]}" | cut -c1-12
}

images=()
build() { # service, target, image
  docker build -q -f "apps/$1/Dockerfile" --target "$2" --provenance=false -t "$3" . >/dev/null
  images+=("$3")
  echo "built $3"
}

for values in platform/values/local/*.yaml; do
  service=$(basename "$values" .yaml)
  tag=$(tag_of "$service")
  build "$service" service "localhost/$service:$tag"
  if [[ -d "apps/$service/migrations" ]]; then
    build "$service" migrations "localhost/$service-migrations:$tag"
  fi
done
# One log sidecar image, run by every service.
sidecar_tag=$(tag_of logger-sidecar)
build logger-sidecar service "localhost/logger-sidecar:$sidecar_tag"
kind load docker-image --name "$cluster" "${images[@]}"

# Only now, so a failed build or load leaves no uncommitted change behind.
for values in platform/values/local/*.yaml; do
  tag=$(tag_of "$(basename "$values" .yaml)")
  sed -i.bak -E "s/^  tag: .*/  tag: \"$tag\"/" "$values" && rm "$values.bak"
done
chart=platform/charts/service/values.yaml
sed -i.bak -E "/^loggerSidecar:/,/tag:/ s/^    tag: .*/    tag: \"$sidecar_tag\"/" "$chart" && rm "$chart.bak"

released=(platform/values/local "$chart")
if [[ -n "$(git status --porcelain -- "${released[@]}")" ]]; then
  git commit -q -m "chore(release): update local image tags" -- "${released[@]}"
fi
gitea push "$remote" HEAD:main
