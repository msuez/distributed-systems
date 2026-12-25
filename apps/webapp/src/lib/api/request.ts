import { tracedFetch } from '../telemetry/traced-fetch';
import { type ApiResult, type ProblemCode, problemCodes } from './contract';

const DEFAULT_API_URL = 'http://localhost:8088';
const TIMEOUT_MS = 5000;

const codeByStatus: Record<number, ProblemCode> = {
  401: 'unauthenticated',
  429: 'rate_limited',
  502: 'service_unavailable',
  503: 'service_unavailable',
  504: 'service_unavailable',
};

const isProblemCode = (value: unknown): value is ProblemCode =>
  problemCodes.includes(value as ProblemCode);

const failure = async (response: Response): Promise<ApiResult<never>> => {
  const problem: { code?: unknown } | null = await response.json().catch(() => null);
  const code = isProblemCode(problem?.code)
    ? problem.code
    : (codeByStatus[response.status] ?? 'internal_error');
  const retryAfter = Number(response.headers.get('Retry-After'));
  return { ok: false, code, ...(retryAfter > 0 && { retryAfter }) };
};

const send = async <T>(
  path: string,
  init: RequestInit | undefined,
  read: (response: Response) => Promise<T>,
): Promise<ApiResult<T>> => {
  const base = process.env.API_URL || DEFAULT_API_URL;
  try {
    const response = await tracedFetch(base, path, {
      ...init,
      cache: 'no-store',
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
    if (!response.ok) return await failure(response);
    try {
      return { ok: true, data: await read(response) };
    } catch {
      return { ok: false, code: 'internal_error' };
    }
  } catch {
    return { ok: false, code: 'service_unavailable' };
  }
};

export const apiRequest = <T>(path: string, init?: RequestInit) =>
  send(path, init, async (response) => (await response.json()) as T);

// For operations whose success answer has no body.
export const apiSend = (path: string, init?: RequestInit) =>
  send(path, init, async () => undefined);
