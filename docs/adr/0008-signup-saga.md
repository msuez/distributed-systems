# 8. Sign-up is an orchestrated saga over RabbitMQ

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

A registration changes two databases: the user in auth-service and the contact in
notification-service. No transaction spans both, and either service or the broker can be down.

## Decision

- auth-service orchestrates. One transaction stores the pending user, the saga and the command to
  create the contact, and the API answers at once. The reply makes the user active or rejected.
- Commands leave through an outbox: one relay at a time publishes in order, waits for the broker's
  confirmation and deletes the row. Consumers record each message in an inbox in the transaction of
  its effect. Delivery is at least once, and repeating a message changes nothing.
- A refusal, or 60 seconds without an answer, compensates: the user is rejected, their name, email and
  password hash are erased, the email is free again, and the contact is deleted. Deletion leaves a
  tombstone, so a late command cannot create the contact again.
- A saga ends once. Ending it is an update conditional on it being open, so late and contradicting
  replies are ignored.
- A failing command waits about 1, 5 and 30 seconds in delay queues and then goes to a dead-letter
  queue, which keeps it for 7 days because it can hold a name and an email.
  Deleting a contact is the exception: it is retried every 30 seconds until it succeeds, because giving
  up would keep the personal data of someone whose registration failed.
- RabbitMQ is not part of readiness: without it, sign-ups are accepted and wait.
- Only active profiles are cached, which replaces the last consequence of [ADR 7](0007-cache-aside.md):
  no later change needs to invalidate one. Activation, not sign-up, now drops the cached list.

## Consequences

Users wait for a moment before they can sign in, and the web app shows that progress. If the broker or
notification-service is down for longer than the deadline, sign-ups in that window are rejected and
have to be repeated. Until the broker returns, their undelivered commands stay in the outbox. A
command that keeps failing gives up after about 40 seconds, so an outage of MySQL that long also
rejects sign-ups. Users registered before this decision, or by an old replica during its rollout, have
no contact. Queue arguments cannot change once a queue exists:
changing one takes a new queue name.

Rolling auth-service back leaves unfinished registrations pending, with their email taken, because the
old version has no sweeper. Rolling forward again rejects them. To free them without that, run in the
`auth` database:

```sql
WITH ended AS (
  UPDATE signup_sagas SET status = 'compensated', updated_at = now() WHERE status = 'started' RETURNING user_id
)
UPDATE users SET status = 'rejected', name = '', email = '', password_hash = '', updated_at = now()
WHERE id IN (SELECT user_id FROM ended);
```

Their contacts, if any, then have to be deleted in notification-service by hand.
