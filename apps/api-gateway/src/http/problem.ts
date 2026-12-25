import { Code, ConnectError } from '@connectrpc/connect';

export interface Problem {
  title: string;
  status: number;
  code: string;
}

const problem = (status: number, code: string, title: string): Problem => ({ title, status, code });

const internal = problem(500, 'internal_error', 'Something went wrong');
export const notFound = problem(404, 'not_found', 'Not found');
const unavailable = problem(503, 'service_unavailable', 'Try again in a moment');
/** One generic title, so a caller cannot tell which check failed. */
const unauthenticated = problem(401, 'unauthenticated', 'Authentication required');

const rateLimited = problem(429, 'rate_limited', 'Too many requests');

/** Statuses whose answer never depends on the error's message. */
const byStatus: Record<number, Problem> = {
  401: unauthenticated,
  404: notFound,
  429: rateLimited,
  503: unavailable,
};

export const httpError = (status: 401 | 429 | 503, cause?: unknown) =>
  Object.assign(new Error(`HTTP ${status}`, { cause }), { status });

/** Uses the service's message only for errors the client can correct. */
export function toProblem(error: unknown): Problem {
  if (error instanceof ConnectError) return fromRpc(error);
  const { status, message } = error as { status?: unknown; message?: unknown };
  if (typeof status !== 'number') return internal;
  const fixed = byStatus[status];
  if (fixed) return fixed;
  if (status >= 400 && status < 500) return problem(status, 'invalid_request', String(message));
  return internal;
}

function fromRpc({ code, rawMessage }: ConnectError): Problem {
  switch (code) {
    case Code.InvalidArgument:
      return problem(400, 'invalid_request', rawMessage);
    case Code.NotFound:
      return notFound;
    case Code.AlreadyExists:
      return problem(409, 'already_exists', rawMessage);
    case Code.Aborted:
      return problem(409, 'request_in_progress', rawMessage);
    case Code.FailedPrecondition:
      return problem(422, 'idempotency_key_reused', rawMessage);
    case Code.Unavailable:
    case Code.DeadlineExceeded:
    case Code.ResourceExhausted:
    case Code.Canceled:
    // An older auth-service, while a new version rolls out.
    case Code.Unimplemented:
      return unavailable;
    case Code.Unauthenticated:
      return unauthenticated;
    default:
      return internal;
  }
}
