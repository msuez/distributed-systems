import { getUser } from '@/lib/api/gateway';
import { isUserId, type SignupProgress, toProgress } from './progress';

/** Server side: only the state travels on, never the rest of the user. */
export const loadProgress = async (id: string): Promise<SignupProgress> =>
  isUserId(id) ? toProgress(await getUser(id)) : { state: 'unknown' };
