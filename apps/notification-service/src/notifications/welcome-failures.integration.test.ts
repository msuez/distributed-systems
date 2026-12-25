import { proxyTo } from '@ds/messaging/testing/proxy.ts';
import { describe, expect, it, vi } from 'vitest';
import { databaseUrl, newId } from '../testing/database.ts';
import { welcomeSuite } from '../testing/welcome.ts';
import type { Mailer } from './application/ports.ts';

const suite = welcomeSuite();
const { service, contact, recorded, handled, event, emulator } = suite;
const wait = { timeout: 30_000 };

describe('a UserRegistered event that meets a failure', () => {
  it('sends the same Message-ID again when it failed between sending and recording', async () => {
    const { userId } = await contact();
    let crashed = false;
    const crashing: Mailer = {
      async send(email) {
        await emulator.send(email);
        if (!crashed) {
          crashed = true;
          throw new Error('crashed before recording');
        }
      },
    };
    service({ mailer: crashing });
    await suite.kafka().send([event(userId)]);
    await handled(1);

    expect(suite.emails).toHaveLength(2);
    expect(suite.emails[1]?.messageId).toBe(suite.emails[0]?.messageId);
  });

  it.each(['missing', 'deleted'])('sends nothing when the contact is %s', async (kind) => {
    const userId = kind === 'missing' ? newId() : (await contact('Gone', true)).userId;
    const messageId = newId();
    service();
    await suite.kafka().send([event(userId, messageId)]);
    await handled(1);

    expect(suite.emails).toEqual([]);
    expect(await recorded(messageId)).toEqual([]);
    expect(suite.logs.join()).toContain('no contact');
  });

  it('waits for MySQL to come back, and then sends', async () => {
    const { userId, email } = await contact();
    const proxy = await proxyTo(databaseUrl);
    try {
      service({ url: proxy.url });
      await suite.kafka().send([event(newId())]);
      await handled(1);
      const away = proxy.cut(4000);
      await suite.kafka().send([event(userId)]);
      await vi.waitFor(() => expect(suite.logs.join()).toContain('will retry'), wait);
      expect(suite.emails).toEqual([]);
      await away;
      await handled(2);
      expect(suite.emails).toHaveLength(1);
      expect(suite.logs.join()).not.toContain(email);
    } finally {
      await proxy.close();
    }
  });
});
