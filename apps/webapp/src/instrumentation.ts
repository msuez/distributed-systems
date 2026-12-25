// Next calls this once, before it serves. The edge runtime has no telemetry.
export async function register() {
  if (process.env.NEXT_RUNTIME === 'nodejs') {
    const { startTelemetry } = await import('./lib/telemetry/start');
    startTelemetry();
  }
}
