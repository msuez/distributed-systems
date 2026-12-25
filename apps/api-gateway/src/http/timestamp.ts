/** A protobuf timestamp as ISO 8601. A response without one breaks the service contract. */
export function isoTime(time: { seconds: bigint; nanos: number } | undefined) {
  if (!time) throw new Error('response without a timestamp');
  return new Date(Number(time.seconds) * 1000 + Math.floor(time.nanos / 1e6)).toISOString();
}
