import { timestampFromDate } from '@bufbuild/protobuf/wkt';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { bytes, migrate, newId } from '../testing/database.ts';
import { testService } from '../testing/service.ts';

let service: Awaited<ReturnType<typeof testService>>;
beforeAll(migrate);
afterEach(() => service.close());

const inMinutes = (minutes: number) => timestampFromDate(new Date(Date.now() + minutes * 60_000));
/** Recognisable wherever it ends up. */
const newToken = () => `token-${newId()}`;

async function contact() {
  const userId = newId();
  const sql = 'INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)';
  await service.db.rows(sql, [bytes(userId), 'Ada', `ada.${userId.slice(-12)}@example.com`]);
  return userId;
}

/** A null expiry leaves the field out. */
const send = (
  userId: string,
  rescueToken: string,
  expiresAt: ReturnType<typeof inMinutes> | null = inMinutes(15),
  messageId = newId(),
) =>
  service.auth.rpcAsyncRequest(
    'notification:send-recovery',
    { userId, rescueToken, ...(expiresAt && { expiresAt }) },
    { messageId },
  );
const recorded = (messageId: string) =>
  service.db.rows('SELECT kind FROM notifications WHERE id = ?', [bytes(messageId)]);
const dead = () => service.broker.queue('notification', '.dead');
const deadCount = (count: number) =>
  vi.waitFor(async () => expect(await service.broker.count(dead())).toBe(count), {
    timeout: 10_000,
  });

describe('a send-recovery command', () => {
  it('writes the link to stdout once, however often it arrives, and logs no token', async () => {
    service = await testService();
    const userId = await contact();
    const [token, messageId] = [newToken(), newId()];
    await send(userId, token, inMinutes(15), messageId);
    await vi.waitFor(async () => expect(await recorded(messageId)).toHaveLength(1), {
      timeout: 10_000,
    });
    await send(userId, token, inMinutes(15), messageId);
    await vi.waitFor(() => expect(service.logs().join()).toContain('already-sent'), {
      timeout: 10_000,
    });
    await service.settled();
    expect(service.emails).toHaveLength(1);
    expect(JSON.parse(service.emails[0] ?? '').text).toContain(
      `http://app.localhost:8090/settings/password?token=${token}`,
    );
    expect(await recorded(messageId)).toEqual([{ kind: 'recovery' }]);
    expect(service.logs().join()).not.toContain(token);
  });

  it('is acknowledged without an email once expired, or without a contact', async () => {
    service = await testService();
    const token = newToken();
    const [late, unknown] = [newId(), newId()];
    await send(await contact(), token, inMinutes(-1), late);
    await send(newId(), token, inMinutes(15), unknown);

    await vi.waitFor(
      () => {
        expect(service.logs().join()).toContain(late);
        expect(service.logs().join()).toContain(unknown);
      },
      { timeout: 10_000 },
    );
    await service.settled();
    expect(service.emails).toEqual([]);
    expect([await recorded(late), await recorded(unknown)]).toEqual([[], []]);
    expect(await service.broker.count(dead())).toBe(0);
    expect(service.logs().join()).not.toContain(token);
  });

  it.each([
    ['no expiry', newToken(), null],
    ['no token', '', inMinutes(15)],
  ])('ends in the dead queue with %s, sending nothing', async (_case, token, expiresAt) => {
    service = await testService();
    await send(await contact(), token, expiresAt);

    await deadCount(1);
    expect(service.emails).toEqual([]);
    expect(service.logs().join()).toContain('InvalidCommand');
    if (token) expect(service.logs().join()).not.toContain(token);
  });

  it('keeps the token out of the lines about a command it gave up', async () => {
    const token = newToken();
    service = await testService({
      mailer: {
        async send({ text }) {
          throw new Error(`refused: ${text}`);
        },
      },
    });
    await send(await contact(), token);

    await deadCount(1);
    expect(service.logs().join()).toContain('command moved to the dead queue');
    expect(service.logs().join()).not.toContain(token);
  });
});
