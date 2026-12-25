import type { Metadata } from 'next';
import { randomKey } from '@/features/auth/random-key';
import { InvalidLink } from '@/features/recovery/invalid-link';
import { ResetPasswordCard } from '@/features/recovery/reset-password-card';
import { parseResetToken } from '@/features/recovery/reset-token';

// The address carries a credential: see also the headers and logging in next.config.ts.
export const metadata: Metadata = {
  title: 'Choose a new password',
  robots: { index: false, follow: false },
};

type Props = { searchParams: Promise<{ token?: string | string[] }> };

export default async function NewPasswordPage({ searchParams }: Props) {
  const token = parseResetToken((await searchParams).token);
  if (!token) return <InvalidLink />;
  return <ResetPasswordCard token={token} initialKey={randomKey()} />;
}
