import type { ProblemCode } from '@/lib/api/contract';
import { errorMessage } from './messages';
import type { FieldErrors } from './validation';

export type FormState = {
  code?: ProblemCode;
  message?: string;
  fieldErrors?: FieldErrors;
  // What was typed, so it survives the reset that follows a form action. Never the password.
  values?: { name?: string; email?: string };
  // Password recovery.
  sent?: boolean;
  invalidLink?: boolean;
  // The key to send again, for forms posted without JavaScript.
  retryKey?: string;
};

export const failed = (code: ProblemCode, retryAfter?: number): FormState => ({
  code,
  message: errorMessage(code, retryAfter),
});

export const field = (data: FormData, name: string) => String(data.get(name) ?? '');
