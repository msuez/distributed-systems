'use client';

import { MailCheck } from 'lucide-react';
import { useEffect, useRef } from 'react';

// One text for every outcome: it must not tell whether an account exists.
export function SentNotice() {
  const ref = useRef<HTMLParagraphElement>(null);
  useEffect(() => ref.current?.focus(), []);

  return (
    <p
      ref={ref}
      role="status"
      tabIndex={-1}
      className="flex gap-2 rounded-lg border bg-muted p-3 text-sm"
    >
      <MailCheck className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
      If an account uses that address, we sent a link to choose a new password. It is valid for 15
      minutes. We send at most one every 5 minutes.
    </p>
  );
}
