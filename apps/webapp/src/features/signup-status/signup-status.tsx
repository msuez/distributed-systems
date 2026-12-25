'use client';

import { useRef } from 'react';
import { buttonVariants } from '@/components/ui/button';
import type { SignupProgress } from './progress';
import { StatusCard } from './status-card';
import { useSignupProgress } from './use-signup-progress';
import { viewOf } from './views';

type Props = { id: string; initial: SignupProgress; exhausted: boolean };

const interrupted = 'We cannot check right now. We will keep trying.';

export function SignupStatus({ id, initial, exhausted }: Props) {
  const { progress, stopped, checkAgain } = useSignupProgress(id, initial, exhausted);
  const heading = useRef<HTMLHeadingElement>(null);
  const view = viewOf(progress, stopped);
  const note = view === 'waiting' && progress.state === 'unavailable' ? interrupted : undefined;

  return (
    <StatusCard view={view} note={note} headingRef={heading}>
      {view === 'delayed' && (
        // A real link, so it also works without JavaScript.
        <a
          href={`/signup/${id}`}
          className={buttonVariants({ className: 'h-11 w-full' })}
          onClick={(event) => {
            event.preventDefault();
            // The link goes away; the heading takes over the focus it had.
            heading.current?.focus();
            checkAgain();
          }}
        >
          Check again
        </a>
      )}
    </StatusCard>
  );
}
