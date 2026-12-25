'use client';

import { unstable_isUnrecognizedActionError, unstable_rethrow } from 'next/navigation';
import { useActionState, useEffect, useRef, useSyncExternalStore } from 'react';
import { type FormState, failed, field } from './form-state';

// A deploy replaced the build this page came from, so its actions no longer exist.
const outdated = 'This page is out of date. Reload the page and try again.';

type Action = (previous: FormState, data: FormData) => Promise<FormState>;

const subscribe = () => () => {};

// `serverAction` is rendered into the form until the page hydrates, so it works without
// JavaScript: a function defined in the browser cannot be posted to.
export const useFormAction = (action: Action, serverAction?: Action) => {
  const formRef = useRef<HTMLFormElement>(null);
  const hydrated = useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  );
  const enhanced: Action = async (previous, data) => {
    const values = { name: field(data, 'name'), email: field(data, 'email') };
    try {
      return { ...(await action(previous, data)), values };
    } catch (error) {
      unstable_rethrow(error);
      if (unstable_isUnrecognizedActionError(error)) return { message: outdated, values };
      // The app itself could not be reached: keep the form instead of losing it.
      return { ...failed('service_unavailable'), values };
    }
  };
  const [state, formAction, pending] = useActionState<FormState, FormData>(
    serverAction && !hydrated ? serverAction : enhanced,
    {},
  );

  useEffect(() => {
    if (!state.message && !state.fieldErrors) return;
    formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"], [role="alert"]')?.focus();
  }, [state]);

  return { state, formAction, pending, formRef };
};
