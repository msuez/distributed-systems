import type { LucideIcon } from 'lucide-react';
import { buttonVariants } from '@/components/ui/button';

type Props = {
  icon: LucideIcon;
  message: string;
  action: { href: string; label: string };
};

export function DirectoryProblem({ icon: Icon, message, action }: Props) {
  return (
    <div className="grid justify-items-start gap-4 rounded-xl border bg-card p-6">
      <Icon className="size-8 text-destructive" aria-hidden />
      <p role="alert">{message}</p>
      {/* A full document request: it asks the API again and works without JavaScript. */}
      <a href={action.href} className={buttonVariants({ className: 'h-10 px-4' })}>
        {action.label}
      </a>
    </div>
  );
}
