import { Network } from 'lucide-react';
import Link from 'next/link';

export function Brand({ href }: { href: string }) {
  return (
    <Link href={href} className="flex items-center gap-2.5 rounded-md font-semibold tracking-tight">
      <span className="grid size-8 place-items-center rounded-lg bg-primary text-primary-foreground">
        <Network className="size-4.5" aria-hidden />
      </span>
      <span className="whitespace-nowrap">Distributed Systems</span>
    </Link>
  );
}
