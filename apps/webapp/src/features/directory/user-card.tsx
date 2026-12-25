import { Card } from '@/components/ui/card';
import { memberSince } from '@/features/profile/member-since';
import type { UserSummary } from '@/lib/api/contract';
import { initials } from './initials';

export function UserCard({ user }: { user: UserSummary }) {
  return (
    <Card className="h-full flex-row items-center gap-3 px-4">
      <span
        aria-hidden
        className="grid size-11 shrink-0 place-items-center overflow-hidden rounded-full bg-primary/10 font-semibold whitespace-nowrap text-primary dark:bg-primary/20"
      >
        {initials(user.name)}
      </span>
      <div className="min-w-0">
        <p className="text-base font-medium wrap-anywhere">
          {/* Keeps a right-to-left name from reordering its surroundings. */}
          <bdi>{user.name}</bdi>
        </p>
        <p className="text-muted-foreground">
          Member since <time dateTime={user.createdAt}>{memberSince(user.createdAt)}</time>
        </p>
      </div>
    </Card>
  );
}
