#!/usr/bin/env bash
# Installs Argo CD and hands it the root Application, which deploys everything else from local Gitea.
set -euo pipefail
cd "$(dirname "$0")/../../.."
context=kind-distributed-systems
helm upgrade --install argocd argo-cd --repo https://argoproj.github.io/argo-helm \
  --version "$(<infra/local/cluster/argocd-chart-version)" --kube-context "$context" \
  --namespace argocd --create-namespace --values platform/argocd/values/argocd.yaml --wait --timeout 5m
kubectl --context "$context" apply -f platform/argocd/bootstrap/root.yaml
echo "Argo CD is deploying. Follow it with:"
echo "  kubectl --context $context -n argocd get applications -w"
