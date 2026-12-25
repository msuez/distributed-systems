'use server';

import { redirect } from 'next/navigation';
import { type FormState, failed, field } from '@/features/auth/form-state';
import { isRetryable } from '@/features/auth/idempotency-key';
import { loadSession } from '@/features/session/load-session';
import type { ApiResult } from '@/lib/api/contract';
import { requestRecovery } from '@/lib/api/gateway';

// The address comes from the session's profile: nothing the browser sends chooses it.
export async function requestOwnRecoveryAction(_: FormState, data: FormData): Promise<FormState> {
  const session = await loadSession();
  if (session.kind === 'signin') redirect('/signin');
  const key = field(data, 'idempotencyKey');
  const result: ApiResult<undefined> =
    session.kind === 'user'
      ? await requestRecovery({ email: session.user.email }, key)
      : { ok: false, code: session.code };
  if (result.ok) return { sent: true };
  const retryKey = isRetryable(result.code) ? key : undefined;
  return { ...failed(result.code, result.retryAfter), ...(retryKey && { retryKey }) };
}
