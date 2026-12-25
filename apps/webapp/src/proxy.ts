// Lets the recovery forms be posted without JavaScript.
import { type NextRequest, NextResponse } from 'next/server';
import { restoredOrigin } from '@/lib/same-origin';

export function proxy(request: NextRequest) {
  const origin = restoredOrigin(request.headers);
  if (!origin) return NextResponse.next();
  const headers = new Headers(request.headers);
  headers.set('origin', origin);
  return NextResponse.next({ request: { headers } });
}

export const config = { matcher: ['/recovery', '/settings', '/settings/password'] };
