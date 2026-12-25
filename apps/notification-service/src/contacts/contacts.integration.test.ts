import { ContactRejectionReason as Reason } from '@ds/contracts/auth/v1/auth_command_service_pb.js';
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { migrate, newId } from '../testing/database.ts';
import { testService } from '../testing/service.ts';

let service: Awaited<ReturnType<typeof testService>>;

beforeAll(migrate);
beforeEach(async () => {
  service = await testService();
});
afterEach(() => service.close());

const ada = { name: 'Ada Lovelace', email: 'ada@example.com' };
const create = (userId: string, contact = ada, messageId = newId()) =>
  service.auth.rpcAsyncRequest(
    'notification:create-contact',
    { userId, ...contact },
    { messageId },
  );
const erase = (userId: string) =>
  service.auth.rpcAsyncRequest('notification:delete-contact', { userId });
const tombstone = { name: null, email: null, deleted: true };

describe('create-contact', () => {
  it('stores the contact and replies contact-created', async () => {
    const userId = newId();
    await create(userId);

    const reply = await service.reply();
    expect(reply).toMatchObject({ type: 'auth:contact-created', body: { userId } });
    expect(await service.db.contact(userId)).toEqual({ ...ada, deleted: false });
  });

  it('repeats the same reply with the same id when the message repeats', async () => {
    const userId = newId();
    const messageId = newId();
    await create(userId, ada, messageId);
    const first = await service.reply();
    await create(userId, { name: 'Eve', email: 'eve@example.com' }, messageId);

    expect(await service.reply()).toEqual(first);
    expect(await service.db.contact(userId)).toMatchObject(ada);
  });

  it('changes nothing for a user that already has a contact', async () => {
    const userId = newId();
    await create(userId);
    const first = await service.reply();
    await create(userId, { name: 'Eve', email: 'eve@example.com' });

    const second = await service.reply();
    expect(second).toMatchObject({ type: 'auth:contact-created', body: { userId } });
    expect(second.id).not.toBe(first.id);
    expect(await service.db.contact(userId)).toMatchObject(ada);
  });

  it.each(['ada@invalid', 'ada@mail.invalid', 'Ada@Example.INVALID'])(
    'rejects %s as undeliverable and stores nothing',
    async (email) => {
      const userId = newId();
      await create(userId, { name: 'Ada', email });

      expect(await service.reply()).toMatchObject({
        type: 'auth:contact-rejected',
        body: { userId, reason: Reason.UNDELIVERABLE_EMAIL },
      });
      expect(await service.db.contact(userId)).toBeUndefined();
    },
  );
});

describe('delete-contact', () => {
  it('clears personal data, leaves a tombstone and sends no reply', async () => {
    const userId = newId();
    await create(userId);
    await service.reply();
    await erase(userId);
    await erase(userId);

    await vi.waitFor(async () => expect(await service.db.contact(userId)).toEqual(tombstone), {
      timeout: 10_000,
    });
    await service.settled();
    await expect(service.broker.count(service.broker.queue('auth'))).resolves.toBe(0);
  });

  it('leaves a tombstone without a contact, which a later create cannot revive', async () => {
    const userId = newId();
    await erase(userId);
    await vi.waitFor(async () => expect(await service.db.contact(userId)).toEqual(tombstone), {
      timeout: 10_000,
    });
    await create(userId);

    expect(await service.reply()).toMatchObject({
      type: 'auth:contact-rejected',
      body: { userId, reason: Reason.CONTACT_DELETED },
    });
    expect(await service.db.contact(userId)).toEqual(tombstone);
  });
});

describe('logs', () => {
  it('never carry the name or the email, also when a command fails', async () => {
    const secret = { name: `Grace ${'x'.repeat(300)}`, email: 'grace@example.com' };
    await create(newId(), secret);

    await vi.waitFor(() => expect(service.logs().join()).toContain('command retried'), {
      timeout: 10_000,
    });
    expect(service.logs().join()).not.toMatch(/grace/i);
  });
});
