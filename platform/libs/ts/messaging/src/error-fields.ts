/** What is safe to log about an error: messages can carry names or emails, so they are left out. */
export function errorFields(error: unknown) {
  const { name, code } = (error ?? {}) as { name?: unknown; code?: unknown };
  return {
    errorName: typeof name === 'string' ? name : 'unknown',
    ...(typeof code === 'string' && { errorCode: code }),
  };
}
