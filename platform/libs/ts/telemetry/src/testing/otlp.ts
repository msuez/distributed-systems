// Reads the few fields of the OTLP trace and log requests that tests assert on.
import { type Fields, fields, many } from './protobuf.ts';

const text = (message: Fields, field: number) => many(message, field)[0]?.toString('utf8') ?? '';
const hex = (message: Fields, field: number) => many(message, field)[0]?.toString('hex') ?? '';

function value(encoded: Buffer | undefined): string | number | undefined {
  if (!encoded) return undefined;
  const any = fields(encoded);
  if (any.has(1)) return text(any, 1);
  const integer = any.get(3)?.[0];
  return integer === undefined ? undefined : Number(integer);
}

const attributes = (message: Fields, field: number) =>
  Object.fromEntries(
    many(message, field).map((pair) => {
      const entry = fields(pair);
      return [text(entry, 1), value(many(entry, 2)[0])];
    }),
  );

/** The records of every resource and scope of one export request, with their resource. */
function records(body: Buffer) {
  return many(fields(body), 1).flatMap((group) => {
    const resources = fields(group);
    const resource = attributes(fields(many(resources, 1)[0] ?? Buffer.alloc(0)), 1);
    return many(resources, 2).flatMap((scope) =>
      many(fields(scope), 2).map((record) => ({ resource, record: fields(record) })),
    );
  });
}

export const decodeSpans = (body: Buffer) =>
  records(body).map(({ resource, record }) => ({
    resource,
    traceId: hex(record, 1),
    spanId: hex(record, 2),
    parentSpanId: hex(record, 4),
    name: text(record, 5),
    /** 2 server, 3 client, 4 producer, 5 consumer. */
    kind: Number(record.get(6)?.[0] ?? 0),
    attributes: attributes(record, 9),
    /** 2 is an error. */
    status: Number(fields(many(record, 15)[0] ?? Buffer.alloc(0)).get(3)?.[0] ?? 0),
  }));

export const decodeLogs = (body: Buffer) =>
  records(body).map(({ resource, record }) => ({
    resource,
    body: value(many(record, 5)[0]),
    attributes: attributes(record, 6),
    traceId: hex(record, 9),
    spanId: hex(record, 10),
  }));

/** A number travels as eight bytes: a double in field 4, or a signed integer in field 6. */
const numberOf = (point: Fields) => {
  const double = many(point, 4)[0];
  if (double) return double.readDoubleLE();
  return Number(many(point, 6)[0]?.readBigInt64LE() ?? 0);
};

/** Every data point: of a gauge (5), a sum (7) or a histogram (9). */
export const decodeMetrics = (body: Buffer) =>
  records(body).flatMap(({ resource, record }) =>
    [5, 7, 9].flatMap((kind) => {
      const data = many(record, kind)[0];
      if (!data) return [];
      return many(fields(data), 1).map((encoded) => {
        const point = fields(encoded);
        const histogram = kind === 9;
        return {
          resource,
          name: text(record, 1),
          unit: text(record, 3),
          attributes: attributes(point, histogram ? 9 : 7),
          /** A histogram's count. */
          value: histogram ? Number(many(point, 4)[0]?.readBigUInt64LE() ?? 0) : numberOf(point),
        };
      });
    }),
  );
