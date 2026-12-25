import { cn } from 'cn';
import { ArrowLeft, ArrowRight } from 'lucide-react';
import Link from 'next/link';
import { buttonVariants } from '@/components/ui/button';
import { usersHref } from './cursor';

const style = cn(buttonVariants({ variant: 'outline' }), 'h-10 border-input px-4');

export function Pagination({ cursor, nextCursor }: { cursor?: string; nextCursor?: string }) {
  if (!cursor && !nextCursor) return null;

  return (
    <nav aria-label="Pagination" className="flex flex-wrap justify-between gap-3">
      {cursor && (
        <Link href={usersHref()} className={style}>
          <ArrowLeft aria-hidden />
          Newest users
        </Link>
      )}
      {nextCursor && (
        <Link href={usersHref(nextCursor)} className={cn(style, 'ml-auto')}>
          Next page
          <ArrowRight aria-hidden />
        </Link>
      )}
    </nav>
  );
}
