import { Code, ConnectError } from '@connectrpc/connect';
import { isBrokenCircuitError, isBulkheadRejectedError } from 'cockatiel';

/** Callers handle one error type, whether the call failed remotely or was rejected locally. */
export function toRpcError(error: unknown, key: string): ConnectError {
  if (isBrokenCircuitError(error)) {
    return new ConnectError(`${key} circuit is open`, Code.Unavailable);
  }
  if (isBulkheadRejectedError(error)) {
    return new ConnectError(`too many calls to ${key}`, Code.ResourceExhausted);
  }
  return ConnectError.from(error);
}
