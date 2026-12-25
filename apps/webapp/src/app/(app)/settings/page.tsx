import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import { randomKey } from '@/features/auth/random-key';
import { ProfileCard } from '@/features/profile/profile-card';
import { ProfileUnavailable } from '@/features/profile/profile-unavailable';
import { ChangePassword } from '@/features/recovery/change-password';
import { loadSession } from '@/features/session/load-session';

export const metadata: Metadata = { title: 'Settings' };

export default async function SettingsPage() {
  const session = await loadSession();
  if (session.kind === 'signin') redirect('/signin');
  if (session.kind === 'unavailable') {
    return <ProfileUnavailable code={session.code} title="Settings" href="/settings" />;
  }

  return (
    <>
      <h1 className="text-3xl font-semibold tracking-tight">Settings</h1>
      <ProfileCard user={session.user} />
      <ChangePassword initialKey={randomKey()} />
    </>
  );
}
