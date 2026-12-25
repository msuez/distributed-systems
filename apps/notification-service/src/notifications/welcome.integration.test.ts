import { describe, expect, it } from 'vitest';
import { bytes, newId } from '../testing/database.ts';
import { welcomeSuite } from '../testing/welcome.ts';

const suite = welcomeSuite();
const { service, contact, recorded, handled, event } = suite;

describe('a UserRegistered event', () => {
  it('sends one welcome email and remembers it', async () => {
    const { userId, email } = await contact();
    const messageId = newId();
    service();
    await suite.kafka().send([event(userId, messageId)]);
    await handled(1);

    expect(suite.emails).toEqual([
      expect.objectContaining({
        messageId: `<${messageId}@notification-service>`,
        to: 'a***@example.com',
        text: expect.stringContaining('Hello Ada Lovelace,'),
      }),
    ]);
    expect(suite.emails[0]?.text).toContain('http://app.localhost:8090/signin');
    const [row] = await recorded(messageId);
    expect(row).toMatchObject({ user_id: bytes(userId), kind: 'welcome' });
    expect(JSON.stringify([suite.emails, suite.logs])).not.toContain(email);
  });

  it('sends nothing when delivered again or when the whole topic is replayed', async () => {
    const { userId } = await contact();
    const record = event(userId);
    const consumption = service();
    await suite.kafka().send([record, record]);
    await handled(2);
    expect(suite.emails).toHaveLength(1);
    await consumption.close();

    // A group with no offsets reads from the earliest record again.
    await suite.kafka().deleteGroup();
    service();
    await handled(2);
    expect(suite.emails).toHaveLength(1);
  });

  it('finds the notification and the contact by primary key', async () => {
    const userId = bytes((await contact()).userId);
    const id = bytes(newId());
    const insert =
      'INSERT INTO notifications (id, user_id, kind, sent_at) VALUES (?, ?, ?, NOW(3))';
    await suite.db().rows(insert, [id, userId, 'welcome']);
    for (const [sql, key] of [
      ['SELECT 1 FROM notifications WHERE id = ?', id],
      ['SELECT name, email FROM contacts WHERE user_id = ? AND deleted_at IS NULL', userId],
    ] as const) {
      expect(await suite.db().rows(`EXPLAIN ${sql}`, [key])).toEqual([
        expect.objectContaining({ type: 'const', key: 'PRIMARY' }),
      ]);
    }
  });
});
