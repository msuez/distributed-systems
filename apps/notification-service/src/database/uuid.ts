/** UUIDs are stored as BINARY(16), which keeps version 7 ids in time order. */
export const toBytes = (uuid: string) => {
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(uuid)) {
    throw new TypeError('not a UUID');
  }
  return Buffer.from(uuid.replaceAll('-', ''), 'hex');
};

export const fromBytes = (bytes: Buffer) =>
  bytes.toString('hex').replace(/^(.{8})(.{4})(.{4})(.{4})/, '$1-$2-$3-$4-');
