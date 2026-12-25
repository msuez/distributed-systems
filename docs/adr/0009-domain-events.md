# 9. Domain events travel over Kafka

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

A new user gets a welcome email. That is not part of the registration: it must not delay it or make it
fail, and other services may want to react to the same fact later.

## Decision

- auth-service writes `identity.user.registered.v1` in the transaction that activates the user. The
  event carries only the user id, which is also its key, so events of one user stay in order.
- Events have an outbox of their own, `event_outbox`, with its own relay. Kafka being down does not
  hold up commands, RabbitMQ being down does not hold up events, and an older version that still runs
  does not meet rows it cannot send.
- The broker creates no topics. Publisher and consumers create the ones they use, with 3 partitions.
- A consumer commits an offset after handling the record. A failing record is retried in place after
  about 1, 5, 30 and then every 60 seconds, for about 5 minutes, and is then copied to
  `<topic>.<group>.dead`. Records behind it in its partition wait;
  other partitions go on until 10,000 records are queued. One that cannot be decoded is
  copied at once.
- notification-service stores the id of every event it sent an email for and keeps those rows, so
  replaying the topic sends nothing again.
- SMTP is emulated: each email is one JSON line on standard output, with the address masked. It does
  not go through the logger.
- Kafka is not part of readiness.
- The TypeScript client is `@platformatic/kafka`. kafkajs is unmaintained, and
  `@confluentinc/kafka-javascript` 1.11.1 downloads a binary at install time and depends on a version
  of `tar` with known vulnerabilities.

## Consequences

A crash between sending an email and recording it sends it again, with the same `Message-ID`, and so
can a partition that moves to another replica at that moment. If Kafka is down, users register as
usual and their emails follow later.

Users activated by the previous version, during the rollout or after a rollback, get no welcome email.
Events already in `event_outbox` wait for the new version, so do not revert its migration.

Kafka keeps records for 7 days and at most 128 MiB per partition, so a consumer that is away for longer
loses events and a replay reaches no further back. Stop the consumers of a topic before deleting and
creating it again: a running one can miss its first records without a trace.

Events are sent uncompressed: `apache/kafka-native` 4.4.0 fails on snappy, the default of the Go
client. Any other producer has to avoid it too.

Kafka has one broker and one copy of each record, and accepts any client that can reach it. Nothing
raises an alert when a record reaches a dead topic.
