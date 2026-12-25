import type { Metadata } from 'next';
import { headers } from 'next/headers';
import { Suspense } from 'react';
import { readCursor } from '@/features/directory/cursor';
import { DirectorySkeleton } from '@/features/directory/directory-skeleton';
import { UserDirectory } from '@/features/directory/user-directory';

export const metadata: Metadata = { title: 'Users' };

export default async function UsersPage({ searchParams }: PageProps<'/users'>) {
  const param = readCursor((await searchParams).cursor);
  // Streamed content only appears by way of a script, so a document request gets no boundary
  // and arrives whole. Client navigations fetch from script and can show the skeleton, which
  // rules out loading.tsx.
  const streams = (await headers()).get('sec-fetch-dest') === 'empty';
  const directory = <UserDirectory param={param} />;

  return (
    // The public layout centers its child; mb-auto keeps a list at the top.
    <div className="mb-auto grid gap-6">
      <h1 className="text-3xl font-semibold tracking-tight">Users</h1>
      {streams ? (
        <Suspense key={(param.valid && param.cursor) || ''} fallback={<DirectorySkeleton />}>
          {directory}
        </Suspense>
      ) : (
        directory
      )}
    </div>
  );
}
