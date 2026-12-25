import { type JWTVerifyGetKey, jwtVerify } from 'jose';
import { httpError } from '../http/problem.ts';

export interface Session {
  userId: string;
  sessionVersion: number;
}

const rules = {
  algorithms: ['ES256'],
  issuer: 'auth-service',
  audience: 'api-gateway',
  requiredClaims: ['sub', 'exp', 'sv'],
};

/** The largest session version GetProfile can carry, an int32. */
const maxVersion = 2 ** 31 - 1;

export async function verifyToken(token: string, keys: JWTVerifyGetKey): Promise<Session> {
  const { payload } = await jwtVerify(token, keys, rules).catch((error: unknown) => {
    // A failure of the key source already carries its own status.
    throw (error as { status?: number }).status === 503 ? error : httpError(401);
  });
  const { sub, sv } = payload;
  if (!sub || typeof sv !== 'number' || !Number.isInteger(sv) || sv < 0 || sv > maxVersion) {
    throw httpError(401);
  }
  return { userId: sub, sessionVersion: sv };
}
