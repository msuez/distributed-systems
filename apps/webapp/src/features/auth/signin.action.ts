'use server';

import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { SESSION_COOKIE, sessionCookieOptions } from '@/features/session/cookie';
import { signin } from '@/lib/api/gateway';
import { type FormState, failed, field } from './form-state';
import { validateSignin } from './validation';

export async function signinAction(_previous: FormState, data: FormData): Promise<FormState> {
  const body = { email: field(data, 'email').trim(), password: field(data, 'password') };
  const fieldErrors = validateSignin(body);
  if (Object.keys(fieldErrors).length > 0) return { fieldErrors };

  const result = await signin(body);
  if (!result.ok) return failed(result.code, result.retryAfter);
  const { accessToken, expiresAt } = result.data;
  const options = sessionCookieOptions(expiresAt, process.env.COOKIE_SECURE);
  (await cookies()).set(SESSION_COOKIE, accessToken, options);
  redirect('/dashboard');
}
