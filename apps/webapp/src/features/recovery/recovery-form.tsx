'use client';

import { FormAlert } from '@/features/auth/form-alert';
import { FormField } from '@/features/auth/form-field';
import { SubmitButton } from '@/features/auth/submit-button';
import { requestRecoveryAction } from './request-recovery.action';
import { SentNotice } from './sent-notice';
import { useKeyedForm } from './use-keyed-form';

export function RecoveryForm({ initialKey }: { initialKey: string }) {
  const { state, formAction, pending, formRef, key } = useKeyedForm(
    requestRecoveryAction,
    ['email'],
    initialKey,
  );
  if (state.sent) return <SentNotice />;

  return (
    <form ref={formRef} action={formAction} noValidate className="grid gap-4">
      <FormAlert message={state.message} />
      <input type="hidden" name="idempotencyKey" value={key} />
      <FormField
        name="email"
        label="Email"
        type="email"
        autoComplete="email"
        required
        hint="We email you a link to choose a new password."
        defaultValue={state.values?.email}
        error={state.fieldErrors?.email}
      />
      <SubmitButton pending={pending} label="Send link" pendingLabel="Sending…" />
    </form>
  );
}
