# 12. Every connection is declared, and limits sit where they can tell callers apart

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

Until now any pod could reach any other, including the data stores, and Kafka and Redis ask for no
credentials. The gateway limited only the routes that write.

## Decision

- Each service lists its `callers` and `dependencies` in its values file. The chart turns them into an
  Istio `AuthorizationPolicy`, which checks the caller's certificate, port and path, and a
  `NetworkPolicy`, which blocks everything else in both directions. The namespaces `apps`, `data` and
  `observability` deny by default.
- Two layers, because each covers what the other cannot: the mesh knows identities but the data stores
  are outside it, and the network knows only labels and ports.
- Nothing reaches the internet. Sending to Datadog opens port 443, by an explicit value.
- Callers' proxies bound connections and requests per service, and stop using a pod after five 502, 503
  or 504 in a row, for at most half of the pods. They never retry (ADR 3).
- The gateway limits each client: sign-ups, sign-ins and recoveries as before, 300 reads of users a minute,
  and 600 requests of any kind. The ingress has one limit for everybody, 200 requests a second with bursts of 400.
- The ingress receives a request whole, within 10 seconds and up to 64 KiB, before it takes a connection
  to a service. Bounded connections would otherwise let a few slow clients block everybody.
- `make drills` breaks one dependency at a time under load. It runs on its own containers instead of the
  cluster, so that it can be repeated without touching what is deployed.

## Consequences

A new connection needs a line in two values files, the caller's and the other side's, or it fails with a
403, a 503 or a timeout. `make check-policies` tells which connections work.

Limits per client count in each gateway replica, so the real ones are twice as high. The gateway sees the
address that reaches the ingress, and Docker Desktop replaces it: on a laptop every visitor shares one.

Not covered: Argo CD, External Secrets and Istio's control plane keep the policies of their own charts.
Data stores have one replica, so their restart is an outage, which the drills show to be recoverable.
Traffic to the data stores and to the Collector is not encrypted.
