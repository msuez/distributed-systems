#!/usr/bin/env bash
# Renders every chart and validates the result offline. It never contacts a cluster.
set -euo pipefail
cd "$(dirname "$0")/.."
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

field() { awk -v key="$1:" '{ sub(/^ *- /, "") } $1 == key { print $2; exit }' "$2"; }

external() { # name repository chart version
  helm template "$1" "$3" --repo "$2" --version "$4" --namespace "$1" --include-crds \
    -f "platform/argocd/values/$1.yaml" > "$out/$1.yaml"
}

pids=()
for app in platform/argocd/apps/*.yaml; do
  chart=$(field chart "$app")
  [[ -n "$chart" ]] || continue
  external "$(basename "$app" .yaml)" "$(field repoURL "$app")" "$chart" "$(field targetRevision "$app")" &
  pids+=($!)
done
external argocd https://argoproj.github.io/argo-helm argo-cd "$(<infra/local/cluster/argocd-chart-version)" &
pids+=($!)
for pid in "${pids[@]}"; do wait "$pid"; done

helm lint --strict platform/charts/datastores
helm template datastores platform/charts/datastores -n data > "$out/datastores.yaml"
helm lint --strict platform/observability
helm template observability platform/observability -n observability > "$out/observability.yaml"
for values in platform/values/local/*.yaml; do
  helm lint --strict platform/charts/service -f "$values"
  service=$(basename "$values" .yaml)
  helm template "$service" platform/charts/service -n apps -f "$values" > "$out/service-$service.yaml"
done

kubeconform -strict -summary -kubernetes-version 1.37.0 -skip CustomResourceDefinition \
  -schema-location default \
  -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' \
  "$out" platform/cluster platform/argocd/apps platform/argocd/bootstrap
