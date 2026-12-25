import { Code, ConnectError } from '@connectrpc/connect';

export interface Problem {
  title: string;
  status: number;
  code: string;
}

const problem = (status: number, code: string, title: string): Problem => ({ title, status, code });

const internal = problem(500, 'internal_error', 'Something went wrong');
export const notFound = problem(404, 'not_found', 'Not found');

/** Uses the service's message only for errors the client can correct. */
export function toProblem(error: unknown): Problem {
  if (error instanceof ConnectError) return fromRpc(error);
  const { status, message } = error as { status?: unknown; message?: unknown };
  if (status === 404) return notFound;
  if (typeof status === 'number' && status >= 400 && status < 500) {
    return problem(status, 'invalid_request', String(message));
  }
  return internal;
}

function fromRpc({ code, rawMessage }: ConnectError): Problem {
  switch (code) {
    case Code.InvalidArgument:
      return problem(400, 'invalid_request', rawMessage);
    case Code.AlreadyExists:
      return problem(409, 'already_exists', rawMessage);
    case Code.Aborted:
      return problem(409, 'request_in_progress', rawMessage);
    case Code.FailedPrecondition:
      return problem(422, 'idempotency_key_reused', rawMessage);
    case Code.Unavailable:
    case Code.DeadlineExceeded:
    case Code.ResourceExhausted:
      return problem(503, 'service_unavailable', 'Try again in a moment');
    default:
      return internal;
  }
}
