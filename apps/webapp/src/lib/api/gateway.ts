import { headers } from 'next/headers';
import { forwardedHeaders } from './client-ip';
import type {
  PasswordReset,
  PublicUser,
  RecoveryRequest,
  SigninRequest,
  SigninResponse,
  SignupRequest,
  SignupResponse,
  UserList,
  UserProfile,
} from './contract';
import { apiRequest, apiSend } from './request';

const clientHeaders = async () => forwardedHeaders((await headers()).get('x-forwarded-for'));

const postInit = async (
  body: object,
  extra: Record<string, string> = {},
): Promise<RequestInit> => ({
  method: 'POST',
  headers: { 'Content-Type': 'application/json', ...(await clientHeaders()), ...extra },
  body: JSON.stringify(body),
});

const post = async <T>(path: string, body: object, extra?: Record<string, string>) =>
  apiRequest<T>(path, await postInit(body, extra));

export const signup = (body: SignupRequest, idempotencyKey: string) =>
  post<SignupResponse>('/auth/signup', body, { 'Idempotency-Key': idempotencyKey });

export const signin = (body: SigninRequest) => post<SigninResponse>('/auth/signin', body);

export const requestRecovery = async (body: RecoveryRequest, idempotencyKey: string) =>
  apiSend('/auth/recovery', await postInit(body, { 'Idempotency-Key': idempotencyKey }));

export const resetPassword = async (token: string, body: PasswordReset, idempotencyKey: string) =>
  apiSend(
    `/auth/recovery/${encodeURIComponent(token)}`,
    await postInit(body, { 'Idempotency-Key': idempotencyKey }),
  );

export const getUser = async (id: string) =>
  apiRequest<PublicUser>(`/users/${encodeURIComponent(id)}`, { headers: await clientHeaders() });

export const getMe = async (accessToken: string) =>
  apiRequest<UserProfile>('/users/me', {
    headers: { Authorization: `Bearer ${accessToken}`, ...(await clientHeaders()) },
  });

export const listUsers = async (cursor?: string) =>
  apiRequest<UserList>(cursor ? `/users?${new URLSearchParams({ cursor })}` : '/users', {
    headers: await clientHeaders(),
  });
