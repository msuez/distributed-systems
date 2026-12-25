import { exportJWK, generateKeyPair, SignJWT } from 'jose';

export const userId = '0197f5a0-0000-7000-8000-000000000001';

/** A local key pair standing in for auth-service's signing key. */
export async function signingKey(kid = 'key-1') {
  const { privateKey, publicKey } = await generateKeyPair('ES256');
  const jwk = { ...(await exportJWK(publicKey)), kid, alg: 'ES256', use: 'sig' };
  const sign = (claims: Record<string, unknown> = {}) => {
    const now = Math.floor(Date.now() / 1000);
    const defaults = { iss: 'auth-service', aud: 'api-gateway', sub: userId, sv: 3 };
    return new SignJWT({ ...defaults, iat: now, exp: now + 3600, ...claims })
      .setProtectedHeader({ alg: 'ES256', kid })
      .sign(privateKey);
  };
  return { jwk, sign };
}
