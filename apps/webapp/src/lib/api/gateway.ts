import { headers } from 'next/headers';
import { forwardedHeaders } from './client-ip';
import type {
  PublicUser,
  SigninRequest,
  SigninResponse,
  SignupRequest,
  SignupResponse,
  UserList,
  UserProfile,
} from './contract';
import { apiRequest } from './request';

const clientHeaders = async () => forwardedHeaders((await headers()).get('x-forwarded-for'));

const post = async <T>(path: string, body: object, extra: Record<string, string> = {}) =>
  apiRequest<T>(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(await clientHeaders()), ...extra },
    body: JSON.stringify(body),
  });

export const signup = (body: SignupRequest, idempotencyKey: string) =>
  post<SignupResponse>('/auth/signup', body, { 'Idempotency-Key': idempotencyKey });

export const signin = (body: SigninRequest) => post<SigninResponse>('/auth/signin', body);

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
