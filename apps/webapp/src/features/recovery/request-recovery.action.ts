'use server';

import { type FormState, failed, field } from '@/features/auth/form-state';
import { isRetryable } from '@/features/auth/idempotency-key';
import { validateEmail } from '@/features/auth/validation';
import { requestRecovery } from '@/lib/api/gateway';

export async function requestRecoveryAction(_: FormState, data: FormData): Promise<FormState> {
  const email = field(data, 'email').trim();
  const key = field(data, 'idempotencyKey');
  const values = { email };
  const fieldErrors = validateEmail(email);
  if (fieldErrors.email) return { fieldErrors, values };

  const result = await requestRecovery({ email }, key);
  if (result.ok) return { sent: true };
  const retryKey = isRetryable(result.code) ? key : undefined;
  return { ...failed(result.code, result.retryAfter), values, ...(retryKey && { retryKey }) };
}
