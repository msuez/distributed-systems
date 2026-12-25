'use client';

import { useState } from 'react';
import { type FormState, field } from '@/features/auth/form-state';
import { createKeyTracker } from '@/features/auth/idempotency-key';
import { randomKey } from '@/features/auth/random-key';
import { useFormAction } from '@/features/auth/use-form-action';

type Action = (previous: FormState, data: FormData) => Promise<FormState>;

/**
 * A form whose submission carries an idempotency key. `initialKey` comes from the server so a
 * post without JavaScript has one; in the browser the tracker replaces it.
 */
export const useKeyedForm = (action: Action, typed: string[], initialKey: string) => {
  const [keys] = useState(() => createKeyTracker(randomKey));
  const form = useFormAction(async (previous, data) => {
    const values = typed.map((name) => field(data, name));
    data.set('idempotencyKey', keys.keyFor(values, previous.retryKey));
    // A request that never reaches the app throws here and leaves the key unsettled.
    const next = await action(previous, data);
    keys.settle(next.fieldErrors ? undefined : next.code);
    return next;
  }, action);
  return { ...form, key: form.state.retryKey ?? initialKey };
};
