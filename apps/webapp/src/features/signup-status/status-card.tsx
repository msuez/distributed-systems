import { CircleAlert, CircleCheck, CircleHelp, Clock, LoaderCircle } from 'lucide-react';
import Link from 'next/link';
import type { Ref } from 'react';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { copy, type View } from './views';

const icons = {
  waiting: { Icon: LoaderCircle, tone: 'animate-spin text-primary' },
  delayed: { Icon: Clock, tone: 'text-primary' },
  ready: { Icon: CircleCheck, tone: 'text-primary' },
  rejected: { Icon: CircleAlert, tone: 'text-destructive' },
  unknown: { Icon: CircleHelp, tone: 'text-muted-foreground' },
};

type Props = {
  view: View;
  note?: string;
  headingRef?: Ref<HTMLHeadingElement>;
  children?: React.ReactNode;
};

export function StatusCard({ view, note, headingRef, children }: Props) {
  const { title, text, link } = copy[view];
  const { Icon, tone } = icons[view];

  return (
    <div className="mx-auto grid w-full max-w-sm gap-5 text-center">
      {/* One live region that stays mounted: it speaks only when its text changes. */}
      <div role="status" className="grid gap-5">
        <h1
          ref={headingRef}
          tabIndex={-1}
          className="text-balance text-2xl font-semibold tracking-tight"
        >
          {title}
        </h1>
        <Card className="[--card-spacing:--spacing(6)]">
          <CardContent className="grid justify-items-center gap-3">
            <Icon className={`size-10 ${tone}`} aria-hidden />
            <p className="text-balance">{text}</p>
            {note && <p className="text-sm text-muted-foreground">{note}</p>}
          </CardContent>
        </Card>
      </div>
      {link && (
        <Link href={link.href} className={buttonVariants({ className: 'h-11 w-full' })}>
          {link.label}
        </Link>
      )}
      {children}
    </div>
  );
}
