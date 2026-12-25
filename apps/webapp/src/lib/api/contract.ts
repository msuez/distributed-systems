// Hand-written mirror of platform/contracts/openapi/gateway.yaml.
export type UserStatus = 'pending' | 'active' | 'rejected';

export type SignupRequest = { name: string; email: string; password: string };
export type SignupResponse = { id: string; status: UserStatus };
// `name` and `createdAt` are present only when the user is active.
export type PublicUser = { id: string; status: UserStatus; name?: string; createdAt?: string };
export type RecoveryRequest = { email: string };
export type PasswordReset = { password: string };
export type SigninRequest = { email: string; password: string };
export type SigninResponse = { accessToken: string; tokenType: 'Bearer'; expiresAt: string };

export type UserProfile = {
  id: string;
  name: string;
  email: string;
  status: UserStatus;
  createdAt: string;
};

export type UserSummary = { id: string; name: string; createdAt: string };
export type UserList = { users: UserSummary[]; nextCursor?: string };

export const problemCodes = [
  'invalid_request',
  'already_exists',
  'request_in_progress',
  'idempotency_key_reused',
  'service_unavailable',
  'internal_error',
  'not_found',
  'unauthenticated',
  'rate_limited',
] as const;

export type ProblemCode = (typeof problemCodes)[number];

export type ApiResult<T> =
  { ok: true; data: T } | { ok: false; code: ProblemCode; retryAfter?: number };
