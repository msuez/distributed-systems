import { AsyncLocalStorage } from 'node:async_hooks';
import {
  type Context,
  type ContextManager,
  context,
  createContextKey,
  propagation,
  ROOT_CONTEXT,
} from '@opentelemetry/api';

const key = createContextKey('traceparent');
const store = new AsyncLocalStorage<Context>();

/** The least of a tracing SDK: it carries the traceparent header through async code. */
export function enableTracing() {
  context.setGlobalContextManager({
    active: () => store.getStore() ?? ROOT_CONTEXT,
    with: (ctx, fn, thisArg, ...args) => store.run(ctx, () => fn.apply(thisArg, args)),
    bind: (_ctx, target) => target,
    enable() {
      return this;
    },
    disable() {
      return this;
    },
  } satisfies ContextManager);
  propagation.setGlobalPropagator({
    fields: () => ['traceparent'],
    inject: (ctx, carrier, setter) => {
      const value = ctx.getValue(key);
      if (typeof value !== 'string') return;
      setter.set(carrier, 'traceparent', value);
      // What the W3C trace and baggage propagators of a real SDK also write.
      setter.set(carrier, 'tracestate', 'vendor=1');
      setter.set(carrier, 'baggage', 'user=ada');
    },
    extract: (ctx, carrier, getter) => ctx.setValue(key, getter.get(carrier, 'traceparent')),
  });
  return () => {
    context.disable();
    propagation.disable();
  };
}
