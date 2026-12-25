import { cookies } from 'next/headers';
import { SESSION_COOKIE } from './cookie';

export const readSessionToken = async () => (await cookies()).get(SESSION_COOKIE)?.value;
