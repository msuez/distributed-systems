# 4. Use the official AWS emulator for secrets and keys only

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

The cloud must be simulated locally. We tested [aws/aws-emulator](https://github.com/aws/aws-emulator)
in Docker on Apple silicon. STS, KMS, Secrets Manager, S3 and SSM answered basic calls. State lives in
memory, credentials and the certificate change on every start, and the certificate is valid only for
`localhost`. IAM policies are not evaluated.

## Decision

Terraform manages KMS keys and Secrets Manager secrets in the emulator. Databases, cache and brokers
run in the cluster. External Secrets reaches the emulator through a TCP forwarder in its own pod, so
it connects to `localhost` and certificate verification stays on.

## Consequences

Emulator state and Terraform state are disposable and are always recreated together. Secret values come
from a generated, git-ignored file, so they survive that. Nothing here proves IAM permissions correct.
