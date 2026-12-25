'use server';

import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { type FormState, failed, field } from '@/features/auth/form-state';
import { isRetryable } from '@/features/auth/idempotency-key';
import { validateNewPassword } from '@/features/auth/validation';
import { SESSION_COOKIE } from '@/features/session/cookie';
import { resetPassword } from '@/lib/api/gateway';
import { parseResetToken } from './reset-token';

export async function resetPasswordAction(_: FormState, data: FormData): Promise<FormState> {
  const token = parseResetToken(data.get('token'));
  if (!token) return { invalidLink: true };
  const password = field(data, 'password');
  const fieldErrors = validateNewPassword(password);
  if (fieldErrors.password) return { fieldErrors };

  const key = field(data, 'idempotencyKey');
  const result = await resetPassword(token, { password }, key);
  if (!result.ok) {
    if (result.code === 'not_found') return { invalidLink: true };
    const retryKey = isRetryable(result.code) ? key : undefined;
    return { ...failed(result.code, result.retryAfter), ...(retryKey && { retryKey }) };
  }
  // The change ended every session, this browser's included.
  (await cookies()).delete(SESSION_COOKIE);
  redirect('/signin?reset=1');
}
