import Link from 'next/link';
import { buttonVariants } from '@/components/ui/button';
import type { UserList as Page } from '@/lib/api/contract';
import { Pagination } from './pagination';
import { UserCard } from './user-card';

export function UserList({ page, cursor }: { page: Page; cursor?: string }) {
  const { users, nextCursor } = page;

  return (
    <>
      {users.length > 0 ? (
        <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {users.map((user) => (
            <li key={user.id} className="min-w-0">
              <UserCard user={user} />
            </li>
          ))}
        </ul>
      ) : (
        <div className="grid justify-items-start gap-4 rounded-xl border bg-card p-6">
          <p>{cursor ? 'No more users.' : 'No users yet. Be the first one.'}</p>
          {!cursor && (
            <Link href="/signup" className={buttonVariants({ className: 'h-10 px-4' })}>
              Create account
            </Link>
          )}
        </div>
      )}
      <Pagination cursor={cursor} nextCursor={nextCursor} />
    </>
  );
}
