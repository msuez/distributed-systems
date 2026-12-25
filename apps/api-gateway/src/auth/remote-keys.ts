import { createRemoteJWKSet, errors, type JWTVerifyGetKey } from 'jose';
import { httpError } from '../http/problem.ts';

/** The token's fault, not the key server's: the key set was read and does not identify one key. */
const isTokenError = (error: unknown) =>
  error instanceof errors.JWKSNoMatchingKey || error instanceof errors.JWKSMultipleMatchingKeys;

/**
 * The published key set, cached by jose and fetched again for an unknown kid after a cooldown.
 * Failing to obtain a key is a 503, so an outage does not look like an invalid session.
 */
export function remoteKeys(
  url: URL,
  { timeoutMs = 2_000, cooldownMs = 30_000 } = {},
): JWTVerifyGetKey {
  const keys = createRemoteJWKSet(url, {
    timeoutDuration: timeoutMs,
    cooldownDuration: cooldownMs,
  });
  return async (header, token) => {
    try {
      return await keys(header, token);
    } catch (error) {
      throw isTokenError(error) ? error : httpError(503, error);
    }
  };
}
