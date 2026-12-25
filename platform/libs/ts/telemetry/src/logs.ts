// pino's JSON lines, written as before and also handed to the OTLP log pipeline.
import { logs, SeverityNumber } from '@opentelemetry/api';
import { scrub } from './scrub.ts';

interface Destination {
  write(line: string): void;
}

let exporting = false;
export const setLogExport = (on: boolean) => {
  exporting = on;
};

function emit(line: string) {
  // Error messages are free text: the exported copy loses addresses and tokens they may quote.
  const { level, time, msg, ...attributes } = JSON.parse(line, (_key, value) =>
    typeof value === 'string' ? scrub(value) : value,
  );
  // pino counts 10 to 60 from trace to fatal; OTel starts a group of four at the same names.
  const severity = typeof level === 'number' ? (level / 10 - 1) * 4 + 1 : SeverityNumber.INFO;
  logs.getLogger('pino').emit({
    severityNumber: severity,
    body: msg,
    attributes,
    ...(typeof time === 'number' && { timestamp: time }),
  });
}

/**
 * Wraps where a logger writes. The active trace and span ids go with each record, since this runs
 * in the logging call. Returns the destination itself when logs are not exported.
 */
export function logDestination<T extends Destination>(stream: T): T | Destination {
  if (!exporting) return stream;
  return {
    write(line: string) {
      stream.write(line);
      try {
        emit(line);
      } catch {
        // Telemetry never breaks logging.
      }
    },
  };
}
