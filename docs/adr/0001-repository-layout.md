# 1. Three top-level areas

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

Apps, shared platform code and infrastructure change together, but have different owners and tools.

## Decision

Use `apps/`, `platform/` and `infra/`. Contracts and shared libraries live in `platform/`. Generated code is committed so that builds need no generators.

## Consequences

One change can span a contract, its provider and its consumers. A check must detect stale generated code.
