# 10. Rescue tokens exist only in the message that carries them

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

A rescue token is worth as much as a password, and the recovery form must not tell a stranger which
emails have an account. Settings changes the password the same way, so there is one path to protect.

## Decision

- Asking for recovery stores a request and answers. The statement is the same whether or not the email
  has an account, and nothing is sent to a broker, so neither the answer nor its timing tells.
- A worker creates the token when it publishes `notification:send-recovery`, and stores only its
  SHA-256 hash, in one transaction. If publishing fails, the next try creates another token. A message
  the broker did not confirm counts as sent, because every other try could email one more link. This
  is the one command that does not go through the outbox, which would store the token.
- A token is 32 random bytes and works for 15 minutes. A user gets at most one every 5 minutes, whoever
  asks. A newer one does not end the older ones: anyone who knows an email can ask for a link, and
  could otherwise keep its owner from ever using one.
- Setting the password uses up the user's tokens and raises their session version in the same
  transaction, which ends every session.
- An unknown, used, revoked or expired token gets the same answer, before any password is hashed.
- The gateway logs route templates, never paths. The page that takes the token sends
  `Referrer-Policy: no-referrer` and is not cached.

## Consequences

The token is in a RabbitMQ queue until it is delivered, and in the dead-letter queue for up to 7 days
if it never is, long after it expired. The emulated email prints it on the standard output of
notification-service: whoever reads that log can take over the account. A real SMTP server would replace
that. Anything that records URLs, such as access logs or traces, has to leave these out.

A crash between publishing and committing sends a link that does not work, followed by one that does. A
link lost with the broker is not sent again: the user asks for another after 5 minutes. While the broker
hangs, the worker holds the row of one user for up to 3 seconds, and a reset by that user may get a 503.

The previous notification-service does not know the new command and dead-letters it, so links asked for
while both versions run may never arrive.

Users registered before [ADR 8](0008-signup-saga.md) have no contact and get no email.
