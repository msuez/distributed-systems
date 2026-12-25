import { parseProgress, type SignupProgress } from './progress';

const TIMEOUT_MS = 8000;

/** Browser side: asks the web app, never the gateway. */
export const checkProgress = async (id: string): Promise<SignupProgress> => {
  try {
    const response = await fetch(`/signup/${id}/status`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    return parseProgress(response.ok ? await response.json() : null);
  } catch {
    return { state: 'unavailable' };
  }
};
