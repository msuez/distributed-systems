import type { Metadata } from 'next';
import { AuthCard } from '@/features/auth/auth-card';
import { randomKey } from '@/features/auth/random-key';
import { RecoveryForm } from '@/features/recovery/recovery-form';

export const metadata: Metadata = { title: 'Recover your password' };

export default function RecoveryPage() {
  return (
    <AuthCard
      title="Recover your password"
      prompt="Remembered it?"
      link={{ href: '/signin', label: 'Sign in' }}
    >
      <RecoveryForm initialKey={randomKey()} />
    </AuthCard>
  );
}
