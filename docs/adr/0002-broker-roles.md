# 2. RabbitMQ for commands, Kafka for events

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

Services need to ask one service to do something, and also to announce facts that several may use.

## Decision

RabbitMQ carries commands (`rpcAsyncRequest` and saga steps), with delayed retries and dead-letter queues. Kafka carries domain events, ordered by key and replayable.

## Consequences

Each message has one obvious home. The cost is operating two brokers.
