import { cookies } from 'next/headers';
import { SESSION_COOKIE } from '@/features/session/cookie';

// A plain route, not a server action, so a page left open across a deploy can still sign out.
export async function POST(request: Request) {
  if (request.headers.get('sec-fetch-site') === 'cross-site') {
    return new Response(null, { status: 403 });
  }
  (await cookies()).delete(SESSION_COOKIE);
  return new Response(null, { status: 303, headers: { Location: '/signin' } });
}
