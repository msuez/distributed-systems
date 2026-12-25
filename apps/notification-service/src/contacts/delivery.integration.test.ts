import type { Messaging } from '@ds/messaging';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { migrate, newId } from '../testing/database.ts';
import { testService } from '../testing/service.ts';

let service: Awaited<ReturnType<typeof testService>>;

beforeAll(migrate);
afterEach(() => service.close());

const command = (userId: string) => ({ userId, name: 'Ada', email: 'ada@example.com' });
const send = (userId: string, messageId: string) =>
  service.auth.rpcAsyncRequest('notification:create-contact', command(userId), { messageId });

/** Fails the first reply, either before it leaves or once the broker has it. */
const failingOnce = (when: 'before-sending' | 'after-sending') => (messaging: Messaging) => {
  let failed = false;
  const rpcAsyncRequest: Messaging['rpcAsyncRequest'] = async (key, body, options) => {
    if (!failed && when === 'before-sending') {
      failed = true;
      throw new Error('broker down');
    }
    await messaging.rpcAsyncRequest(key, body, options);
    if (!failed) {
      failed = true;
      throw new Error('process died before the ack');
    }
  };
  return { ...messaging, rpcAsyncRequest };
};

describe('redelivery', () => {
  it('sends the stored reply when sending it failed the first time', async () => {
    service = await testService({ wrap: failingOnce('before-sending') });
    const userId = newId();
    const messageId = newId();
    await send(userId, messageId);

    const reply = await service.reply();
    expect(reply.body.userId).toBe(userId);
    expect(Buffer.from(reply.id?.replaceAll('-', '') ?? '', 'hex')).toEqual(
      (await service.db.inbox(messageId))?.reply_id,
    );
  });

  it('sends the same reply with the same id when the ack never happened', async () => {
    service = await testService({ wrap: failingOnce('after-sending') });
    const userId = newId();
    await send(userId, newId());

    const first = await service.reply();
    const second = await service.reply();
    expect(second).toEqual(first);
    expect(await service.db.contact(userId)).toMatchObject({ name: 'Ada', deleted: false });
  });
});

describe('concurrent deliveries', () => {
  it('of one message have one effect', async () => {
    service = await testService();
    const userId = newId();
    const messageId = newId();
    await Promise.all(Array.from({ length: 20 }, () => send(userId, messageId)));
    await service.settled();

    const replies = [];
    for (let i = 0; i < 20; i++) replies.push(await service.reply());
    expect(new Set(replies.map((reply) => reply.id)).size).toBe(1);
    await vi.waitFor(async () => expect(await service.db.inbox(messageId)).toBeDefined(), {
      timeout: 10_000,
    });
    expect(service.logs().join()).not.toContain('command retried');
  });
});
