import { proxyTo } from '@ds/messaging/testing/proxy.ts';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { databaseUrl, migrate, newId } from '../testing/database.ts';
import { testService } from '../testing/service.ts';

let service: Awaited<ReturnType<typeof testService>>;
let proxy: Awaited<ReturnType<typeof proxyTo>>;

beforeAll(migrate);
afterEach(async () => {
  await service.close();
  await proxy.close();
});

describe('delete-contact while MySQL is away', () => {
  it('outlasts all the retries and erases the contact once MySQL is back', async () => {
    proxy = await proxyTo(databaseUrl);
    service = await testService({ url: proxy.url });
    const userId = newId();
    await service.auth.rpcAsyncRequest('notification:create-contact', {
      userId,
      name: 'Ada',
      email: 'ada@example.com',
    });
    await service.reply();

    // Longer than the three test delays together.
    const away = proxy.cut(3000);
    await service.auth.rpcAsyncRequest('notification:delete-contact', { userId });
    await away;

    await vi.waitFor(
      async () =>
        expect(await service.db.contact(userId)).toEqual({
          name: null,
          email: null,
          deleted: true,
        }),
      { timeout: 10_000 },
    );
    expect(await service.broker.count(service.broker.queue('notification', '.dead'))).toBe(0);
  });
});
