import { cn } from 'cn';
import Link from 'next/link';
import { buttonVariants } from '@/components/ui/button';
import { RequestPath } from './request-path';

export default function HomePage() {
  return (
    <div className="grid items-center gap-12 lg:grid-cols-[1.2fr_1fr]">
      <div className="grid gap-6">
        <h1 className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
          One account, served by a system you can run on a laptop.
        </h1>
        <p className="max-w-prose text-lg text-pretty text-muted-foreground">
          Create an account, sign in and see your profile, read through an API gateway from the
          service that owns it.
        </p>
        <div className="flex flex-wrap gap-3">
          <Link href="/signup" className={buttonVariants({ className: 'h-11 px-5' })}>
            Create account
          </Link>
          <Link
            href="/signin"
            // cn lets the stronger border replace the variant's, which is faint in light.
            className={cn(buttonVariants({ variant: 'outline' }), 'h-11 border-input px-5')}
          >
            Sign in
          </Link>
          <Link
            href="/users"
            className={cn(buttonVariants({ variant: 'outline' }), 'h-11 border-input px-5')}
          >
            Browse users
          </Link>
        </div>
      </div>
      <RequestPath />
    </div>
  );
}
