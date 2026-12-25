'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';

export function UsersLink() {
  const pathname = usePathname();

  return (
    <Link
      href="/users"
      aria-current={pathname === '/users' ? 'page' : undefined}
      className="flex h-10 items-center rounded-lg px-2.5 text-sm font-medium text-muted-foreground hover:bg-muted hover:text-foreground aria-[current=page]:bg-muted aria-[current=page]:text-foreground"
    >
      Users
    </Link>
  );
}
