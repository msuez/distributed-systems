'use client';

import { useState } from 'react';
import { FormAlert } from './form-alert';
import { FormField } from './form-field';
import { field } from './form-state';
import { createKeyTracker } from './idempotency-key';
import { randomKey } from './random-key';
import { signupAction } from './signup.action';
import { SubmitButton } from './submit-button';
import { useFormAction } from './use-form-action';

export function SignupForm() {
  const [keys] = useState(() => createKeyTracker(randomKey));
  const { state, formAction, pending, formRef } = useFormAction(async (previous, data) => {
    const typed = ['name', 'email', 'password'].map((name) => field(data, name));
    data.set('idempotencyKey', keys.keyFor(typed));
    // A request that never reaches the app throws here and leaves the key unsettled.
    const next = await signupAction(previous, data);
    keys.settle(next.fieldErrors ? undefined : next.code);
    return next;
  });

  return (
    <form ref={formRef} action={formAction} noValidate className="grid gap-4">
      <FormAlert message={state.message} />
      <FormField
        name="name"
        label="Name"
        autoComplete="name"
        required
        defaultValue={state.values?.name}
        error={state.fieldErrors?.name}
      />
      <FormField
        name="email"
        label="Email"
        type="email"
        autoComplete="email"
        required
        defaultValue={state.values?.email}
        error={state.fieldErrors?.email}
      />
      <FormField
        name="password"
        label="Password"
        type="password"
        autoComplete="new-password"
        required
        hint="10 to 128 characters."
        error={state.fieldErrors?.password}
      />
      <SubmitButton pending={pending} label="Create account" pendingLabel="Creating account…" />
    </form>
  );
}
