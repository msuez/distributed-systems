// A client span per statement. Every value travels apart from the text, which has only placeholders.
import { context, SpanKind, SpanStatusCode, trace } from '@opentelemetry/api';

/** `SELECT contacts`: the operation and the table, which name the statement without its values. */
const spanName = (sql: string) => {
  const operation = /^\s*(\w+)/.exec(sql)?.[1] ?? 'QUERY';
  const table = /\b(?:FROM|INTO|UPDATE)\s+(\w+)/i.exec(sql)?.[1];
  return table ? `${operation} ${table}` : operation;
};

/** Traces `run` when something is being traced: background clean-up starts no trace of its own. */
export async function traced<T>(sql: string, run: () => Promise<T>): Promise<T> {
  if (!trace.getSpan(context.active())) return run();
  const attributes = { 'db.system.name': 'mysql', 'db.query.text': sql };
  const span = trace
    .getTracer('notification-service')
    .startSpan(spanName(sql), { kind: SpanKind.CLIENT, attributes });
  try {
    return await run();
  } catch (error) {
    // The code only: the server's messages quote the values.
    const { code } = error as { code?: unknown };
    span.setAttribute('error.type', typeof code === 'string' ? code : 'unknown');
    span.setStatus({ code: SpanStatusCode.ERROR });
    throw error;
  } finally {
    span.end();
  }
}
