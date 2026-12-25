# 6. Sessions are short signed tokens held by the web app

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

The gateway must know who is calling without asking for a password each time, and a password change
must end the sessions opened before it.

## Decision

- auth-service signs a one-hour ES256 JWT and publishes its public key as a JWKS. Only it holds the
  private key.
- The gateway verifies signature, issuer, audience and expiry. auth-service then compares the token's
  session version with the user's, so raising that number ends every earlier session.
- The web app keeps the token in an `httpOnly` cookie and calls the gateway from the server. Browser
  code never sees it.
- Failing to reach auth-service answers 503, never 401, so an outage signs nobody out.
- The gateway limits sign-in and sign-up attempts per client address.

## Consequences

Signing out deletes the cookie, but a copied token works until it expires or the session version
rises. There is no refresh token, so users sign in again after an hour. Rate limits are counted in
each gateway process: two replicas allow up to twice the limit. Attempts against one account from many
addresses are not limited yet.
