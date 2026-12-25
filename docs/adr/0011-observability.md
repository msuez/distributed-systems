# 11. OpenTelemetry everywhere, with Datadog as an optional destination

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

One signup crosses HTTP, gRPC, two brokers and two databases, so a failure cannot be followed from the
logs of one service. The system has to work without a Datadog account, and telemetry must not become the
place where rescue tokens, passwords and emails leak.

## Decision

- Applications only know OpenTelemetry. Without its environment variables they send nothing and behave the
  same.
- Traces and metrics go to a Collector, and from there to Jaeger, which keeps them in memory. Logs go to
  `logger-sidecar` in the same pod. Both also send to Datadog when a Kubernetes Secret with a key exists.
- Applications still write their logs to standard output, so a broken sidecar never hides them.
- Trace context travels in `traceparent`, in HTTP and gRPC headers and in message headers. The outbox
  stores it with each row, so the trace goes on when the message is sent later.
- Nothing waits for telemetry: buffers are bounded, and what does not fit is dropped and counted.
- Spans are named by route template, RPC method or message type. URLs lose their query and token in the
  application, and the Collector removes them again. SQL is recorded with placeholders only.
- The emulated email contains the recovery link, so it is only written to standard output.

## Consequences

Secrets in spans have to get past two barriers, the application and the Collector. Logs of the Go services
have only one, `logger-sidecar`, because their exported copy is not scrubbed in the process; those of the
Node services have both. Patterns only catch what they describe: a new kind of secret needs its own rule and
test. Any run of 43 or more base64url characters is masked, so a very long identifier is too.

A native sidecar counts towards the readiness of its pod: if it crashes, the pod leaves its Service until it
is back. Its memory is therefore bounded by bytes and by decoded values, and it has no readiness probe. The
web app exits as soon as Next closes, so its last seconds of metrics are lost.

Traces are lost when Jaeger restarts. Metrics
have no local dashboard. The web app has no logger of its own, so it sends traces and metrics only, and its
errors are on standard output. Every trace is kept, which only suits a system with this little traffic.
Delivery to Datadog is tested against a fake server until someone adds a real key.
