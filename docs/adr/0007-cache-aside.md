# 7. Public profiles are cached aside in Redis

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

The user directory is public, so its reads can grow without any account behind them. The same few
pages are read far more often than users sign up.

## Decision

- auth-service caches the first list page for a minute and public profiles for five, with random
  jitter. Later pages are read directly: they are cheap, and made-up cursors could fill Redis.
  Emails, password hashes and tokens never enter Redis. Sign-in and `/users/me` are not cached.
- One caller per key loads from PostgreSQL: first within the process, then across processes through a
  short Redis lock. Others wait up to 300 ms and then read the database without writing.
- Invalidation follows the commit and deletes value and lock together. Only the lock's owner may
  store a value, so an old read cannot overwrite an invalidation.
- List keys contain a random generation token. A sign-up replaces it, which drops the page in every
  size at once.
- Any Redis failure means reading PostgreSQL. Redis is not part of readiness.

## Consequences

If Redis fails exactly when a list should be invalidated, the list stays old until its entries expire,
about a minute. A hanging Redis adds about 150 ms to each read. Whatever changes a user's status must
also invalidate that user's profile.
