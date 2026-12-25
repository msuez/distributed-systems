import { CircleCheck } from 'lucide-react';
import type { Metadata } from 'next';
import { AuthCard } from '@/features/auth/auth-card';
import { SigninForm } from '@/features/auth/signin-form';

export const metadata: Metadata = { title: 'Sign in' };

type Props = { searchParams: Promise<{ registered?: string }> };

export default async function SigninPage({ searchParams }: Props) {
  const { registered } = await searchParams;

  return (
    <AuthCard
      title="Sign in"
      prompt="New here?"
      link={{ href: '/signup', label: 'Create account' }}
    >
      {registered === '1' && (
        <p role="status" className="flex gap-2 rounded-lg border bg-muted p-3 text-sm">
          <CircleCheck className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
          Your registration was received. Sign in below; if it does not work yet, wait a few seconds
          and try again.
        </p>
      )}
      <SigninForm />
    </AuthCard>
  );
}
