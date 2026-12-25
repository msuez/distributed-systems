import type { Metadata } from 'next';
import { AuthCard } from '@/features/auth/auth-card';
import { SignupForm } from '@/features/auth/signup-form';

export const metadata: Metadata = { title: 'Create account' };

export default function SignupPage() {
  return (
    <AuthCard
      title="Create your account"
      prompt="Already registered?"
      link={{ href: '/signin', label: 'Sign in' }}
    >
      <SignupForm />
    </AuthCard>
  );
}
