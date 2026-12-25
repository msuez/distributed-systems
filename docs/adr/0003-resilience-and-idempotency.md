# 3. Callers own retries, owners own idempotency

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

Retries are only safe when repeating a call has no further effect, and nested retries multiply load during an outage.

## Decision

The RPC library applies deadline, retry with full jitter, circuit breaker and bulkhead. Breaker and bulkhead are per method, so a flood of slow calls to one method, such as sign-in, does not cut off the others. Mesh retries are disabled. The service that owns the data stores the idempotency key in the same transaction as the effect.

## Consequences

Only reads and keyed methods are retried. Email stays at-least-once because SMTP cannot join a transaction.
