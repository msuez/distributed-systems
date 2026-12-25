import { CloudOff, Link2Off } from 'lucide-react';
import { errorMessage } from '@/features/auth/messages';
import { listUsers } from '@/lib/api/gateway';
import { type CursorParam, usersHref } from './cursor';
import { DirectoryProblem } from './directory-problem';
import { UserList } from './user-list';

const invalidLink = (
  <DirectoryProblem
    icon={Link2Off}
    message="This page link is not valid."
    action={{ href: usersHref(), label: 'Newest users' }}
  />
);

export async function UserDirectory({ param }: { param: CursorParam }) {
  if (!param.valid) return invalidLink;

  const result = await listUsers(param.cursor);
  if (result.ok) return <UserList page={result.data} cursor={param.cursor} />;
  if (result.code === 'invalid_request') return invalidLink;

  return (
    <DirectoryProblem
      icon={CloudOff}
      message={`We could not load the users. ${errorMessage(result.code, result.retryAfter)}`}
      action={{ href: usersHref(param.cursor), label: 'Try again' }}
    />
  );
}
