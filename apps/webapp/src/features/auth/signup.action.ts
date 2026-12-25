'use server';

import { redirect } from 'next/navigation';
import { signup } from '@/lib/api/gateway';
import { type FormState, failed, field } from './form-state';
import { validateSignup } from './validation';

export async function signupAction(_previous: FormState, data: FormData): Promise<FormState> {
  const body = {
    name: field(data, 'name').trim(),
    email: field(data, 'email').trim(),
    password: field(data, 'password'),
  };
  const fieldErrors = validateSignup(body);
  if (Object.keys(fieldErrors).length > 0) return { fieldErrors };

  const result = await signup(body, field(data, 'idempotencyKey'));
  if (!result.ok) return failed(result.code, result.retryAfter);
  if (result.data.status === 'rejected') {
    return { code: 'invalid_request', message: 'We could not complete your registration.' };
  }
  redirect('/signin?registered=1');
}
