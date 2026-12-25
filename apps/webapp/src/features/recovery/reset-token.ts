// The shape the contract gives a rescue token. Anything else is never sent to the gateway.
const shape = /^[A-Za-z0-9_-]{43}$/;

export const parseResetToken = (value: unknown): string | undefined =>
  typeof value === 'string' && shape.test(value) ? value : undefined;
