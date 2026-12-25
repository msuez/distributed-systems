'use client';

import { FormAlert } from './form-alert';
import { FormField } from './form-field';
import { signinAction } from './signin.action';
import { SubmitButton } from './submit-button';
import { useFormAction } from './use-form-action';

export function SigninForm() {
  const { state, formAction, pending, formRef } = useFormAction(signinAction);

  return (
    <form ref={formRef} action={formAction} noValidate className="grid gap-4">
      <FormAlert message={state.message} />
      <FormField
        name="email"
        label="Email"
        type="email"
        autoComplete="username"
        required
        defaultValue={state.values?.email}
        error={state.fieldErrors?.email}
      />
      <FormField
        name="password"
        label="Password"
        type="password"
        autoComplete="current-password"
        required
        error={state.fieldErrors?.password}
      />
      <SubmitButton pending={pending} label="Sign in" pendingLabel="Signing in…" />
    </form>
  );
}
