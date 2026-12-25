import type { Metadata } from 'next';
import { redirect } from 'next/navigation';
import { ProfileCard } from '@/features/profile/profile-card';
import { ProfileUnavailable } from '@/features/profile/profile-unavailable';
import { loadSession } from '@/features/session/load-session';

export const metadata: Metadata = { title: 'Dashboard' };

export default async function DashboardPage() {
  const session = await loadSession();
  if (session.kind === 'signin') redirect('/signin');
  if (session.kind === 'unavailable') return <ProfileUnavailable code={session.code} />;

  return (
    <>
      <h1 className="text-3xl font-semibold tracking-tight wrap-anywhere">
        Hello, {session.user.name.split(' ')[0]}
      </h1>
      <ProfileCard user={session.user} />
    </>
  );
}
