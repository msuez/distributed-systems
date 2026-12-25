export function recordingLogger() {
  const lines: string[] = [];
  const write = (fields: object, message: string) => {
    lines.push(JSON.stringify({ ...fields, message }));
  };
  return { logger: { info: write, warn: write, error: write }, lines };
}
