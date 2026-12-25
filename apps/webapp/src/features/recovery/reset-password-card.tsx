'use client';

import { AuthCard } from '@/features/auth/auth-card';
import { FormAlert } from '@/features/auth/form-alert';
import { FormField } from '@/features/auth/form-field';
import { SubmitButton } from '@/features/auth/submit-button';
import { InvalidLink } from './invalid-link';
import { resetPasswordAction } from './reset-password.action';
import { useKeyedForm } from './use-keyed-form';

type Props = { token: string; initialKey: string };

export function ResetPasswordCard({ token, initialKey }: Props) {
  const { state, formAction, pending, formRef, key } = useKeyedForm(
    resetPasswordAction,
    ['token', 'password'],
    initialKey,
  );
  if (state.invalidLink) return <InvalidLink />;

  return (
    <AuthCard
      title="Choose a new password"
      prompt="Changed your mind?"
      link={{ href: '/signin', label: 'Sign in' }}
    >
      <form ref={formRef} action={formAction} noValidate className="grid gap-4">
        <FormAlert message={state.message} />
        <input type="hidden" name="token" value={token} />
        <input type="hidden" name="idempotencyKey" value={key} />
        <FormField
          name="password"
          label="New password"
          type="password"
          autoComplete="new-password"
          required
          hint="10 to 128 characters."
          error={state.fieldErrors?.password}
        />
        <SubmitButton pending={pending} label="Change password" pendingLabel="Changing…" />
      </form>
    </AuthCard>
  );
}
