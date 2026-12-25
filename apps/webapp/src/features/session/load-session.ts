import { getMe } from '@/lib/api/gateway';
import { resolveSession } from './guard';
import { readSessionToken } from './token';

export const loadSession = async () => resolveSession(await readSessionToken(), getMe);
