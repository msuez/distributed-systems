# 5. Deploy to a local cluster with GitOps

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

The system should be deployed the way a real one is, without a registry, a hosted Git server or any
other outside account.

## Decision

- One kind node runs everything. Argo CD reads a Gitea container on kind's Docker network.
- `make release` builds each service, loads it into kind, commits the new image tags and pushes to
  Gitea. A tag is the commit that last changed the service, so unchanged services are not redeployed.
- One root Application manages the rest. Sync waves order them: Istio and External Secrets, then shared
  cluster resources, then data stores, then services.
- Every service uses the same chart. A file in `platform/values/local/` is all a new one needs.
- Pods in `apps` accept only mutual TLS. Data stores stay outside the mesh.
- Images use the `localhost/` prefix, so a missing one fails instead of coming from a public registry.

## Consequences

Release commits appear in this repository's history. Images are loaded before the push, so there is
no window in which Argo CD wants an image the node lacks. Emulator credentials change each time it
starts, so `make aws-access` must follow `make cloud`. Kubernetes keeps its copy of each secret, so
running services do not depend on the emulator.
