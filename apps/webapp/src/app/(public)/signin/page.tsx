import { CircleCheck } from 'lucide-react';
import type { Metadata } from 'next';
import { AuthCard } from '@/features/auth/auth-card';
import { SigninForm } from '@/features/auth/signin-form';

export const metadata: Metadata = { title: 'Sign in' };

type Props = { searchParams: Promise<{ registered?: string; reset?: string }> };

export default async function SigninPage({ searchParams }: Props) {
  const { registered, reset } = await searchParams;
  const notice =
    (reset === '1' && 'Your password was changed. Sign in with your new password.') ||
    (registered === '1' && 'Your account is ready. Sign in below.');

  return (
    <AuthCard
      title="Sign in"
      prompt="New here?"
      link={{ href: '/signup', label: 'Create account' }}
    >
      {notice && (
        <p role="status" className="flex gap-2 rounded-lg border bg-muted p-3 text-sm">
          <CircleCheck className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
          {notice}
        </p>
      )}
      <SigninForm />
    </AuthCard>
  );
}
