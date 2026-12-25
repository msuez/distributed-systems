import { CircleCheck, CircleX, Clock } from 'lucide-react';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import type { UserProfile, UserStatus } from '@/lib/api/contract';
import { memberSince } from './member-since';

const statuses: Record<UserStatus, { label: string; icon: typeof Clock }> = {
  active: { label: 'Active', icon: CircleCheck },
  pending: { label: 'Pending', icon: Clock },
  rejected: { label: 'Rejected', icon: CircleX },
};

export function ProfileCard({ user }: { user: UserProfile }) {
  const { label, icon: StatusIcon } = statuses[user.status];
  const rows = [
    { term: 'Name', value: user.name },
    { term: 'Email', value: user.email },
    {
      term: 'Status',
      value: (
        <span className="inline-flex items-center gap-1.5 rounded-full border bg-muted px-2.5 py-0.5">
          <StatusIcon className="size-3.5 text-primary" aria-hidden />
          {label}
        </span>
      ),
    },
    {
      term: 'Member since',
      value: <time dateTime={user.createdAt}>{memberSince(user.createdAt)}</time>,
    },
  ];

  return (
    <Card className="[--card-spacing:--spacing(6)]">
      <CardHeader>
        <h2 className="text-lg font-medium">Your profile</h2>
      </CardHeader>
      <CardContent>
        <dl className="divide-y">
          {rows.map(({ term, value }) => (
            <div key={term} className="grid gap-1 py-3.5 sm:grid-cols-[10rem_1fr] sm:items-center">
              <dt className="text-muted-foreground">{term}</dt>
              <dd className="min-w-0 font-medium wrap-anywhere">{value}</dd>
            </div>
          ))}
        </dl>
      </CardContent>
    </Card>
  );
}
