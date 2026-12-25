'use client';

import Link from 'next/link';
import { useEffect, useRef } from 'react';
import { buttonVariants } from '@/components/ui/button';

export function InvalidLink() {
  const ref = useRef<HTMLHeadingElement>(null);
  useEffect(() => ref.current?.focus(), []);

  return (
    <div className="mx-auto grid w-full max-w-sm justify-items-center gap-5 text-center">
      <h1 ref={ref} tabIndex={-1} className="text-2xl font-semibold tracking-tight">
        This link is no longer valid
      </h1>
      <p className="text-muted-foreground">
        A link works for 15 minutes, and only until the password is changed.
      </p>
      <Link href="/recovery" className={buttonVariants({ className: 'h-11 px-4' })}>
        Ask for a new link
      </Link>
    </div>
  );
}
