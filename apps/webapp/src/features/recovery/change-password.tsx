'use client';

import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { FormAlert } from '@/features/auth/form-alert';
import { SubmitButton } from '@/features/auth/submit-button';
import { requestOwnRecoveryAction } from './request-own-recovery.action';
import { SentNotice } from './sent-notice';
import { useKeyedForm } from './use-keyed-form';

export function ChangePassword({ initialKey }: { initialKey: string }) {
  const { state, formAction, pending, formRef, key } = useKeyedForm(
    requestOwnRecoveryAction,
    [],
    initialKey,
  );

  return (
    <Card className="[--card-spacing:--spacing(6)]">
      <CardHeader>
        <h2 className="text-lg font-medium">Password</h2>
      </CardHeader>
      <CardContent className="grid gap-4">
        <p className="text-muted-foreground">
          We email you a link to choose a new one. Changing it signs you out everywhere.
        </p>
        {state.sent ? (
          <SentNotice />
        ) : (
          <form ref={formRef} action={formAction} className="grid gap-4">
            <FormAlert message={state.message} />
            <input type="hidden" name="idempotencyKey" value={key} />
            <div className="sm:w-56">
              <SubmitButton pending={pending} label="Change password" pendingLabel="Sending…" />
            </div>
          </form>
        )}
      </CardContent>
    </Card>
  );
}
