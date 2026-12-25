import { CloudOff } from 'lucide-react';
import { buttonVariants } from '@/components/ui/button';
import { errorMessage } from '@/features/auth/messages';
import type { ProblemCode } from '@/lib/api/contract';

type Props = { code: ProblemCode; title?: string; href?: string };

export function ProfileUnavailable({ code, title = 'Dashboard', href = '/dashboard' }: Props) {
  return (
    <>
      <h1 className="text-3xl font-semibold tracking-tight">{title}</h1>
      <div className="grid justify-items-start gap-4 rounded-xl border bg-card p-6">
        <CloudOff className="size-8 text-destructive" aria-hidden />
        <p role="alert">
          We could not load your profile. {errorMessage(code)} You are still signed in.
        </p>
        {/* A full document request: it asks the API again and works without JavaScript. */}
        <a href={href} className={buttonVariants({ className: 'h-10 px-4' })}>
          Try again
        </a>
      </div>
    </>
  );
}
