import { crowd } from './crowd.ts';
import { ada, expect, test } from './fixtures.ts';

test('anyone sees the users, in the order the API sends them', async ({ page, gateway }) => {
  gateway.directory = crowd(3);
  await page.goto('/users');

  await expect(page).toHaveTitle('Users · Distributed Systems');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Users');
  const items = page.getByRole('main').getByRole('listitem');
  await expect(items).toHaveCount(3);
  await expect(items.first()).toContainText('AL');
  await expect(items.first()).toContainText('Ada Lovelace');
  await expect(items.first()).toContainText('Member since December 24, 2026');
  await expect(items.nth(2)).toContainText('Prince');
  await expect(page.getByRole('navigation', { name: 'Pagination' })).toHaveCount(0);
});

test('only the server calls the gateway, with the visitor address', async ({ page, gateway }) => {
  const origins = new Set<string>();
  page.on('request', (request) => origins.add(new URL(request.url()).origin));
  await page.setExtraHTTPHeaders({ 'x-forwarded-for': '6.6.6.6, 203.0.113.7' });
  await page.goto('/users');
  await expect(page.getByRole('main')).toContainText(ada.name);

  expect([...origins]).toHaveLength(1);
  expect(gateway.requests.map(({ path }) => path)).toEqual(['/users']);
  expect(gateway.requests[0]?.headers['x-forwarded-for']).toBe('203.0.113.7');
  expect(gateway.requests[0]?.headers).not.toHaveProperty('authorization');
});

test.describe('without JavaScript', () => {
  test.use({ javaScriptEnabled: false });

  test('the pages are reachable through plain links', async ({ page, gateway }) => {
    gateway.directory = crowd(23);
    gateway.delayMs = 300;
    await page.goto('/users');
    const items = page.getByRole('main').getByRole('listitem');
    await expect(items).toHaveCount(20);
    await expect(items.first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Newest users' })).toHaveCount(0);

    await page.getByRole('link', { name: 'Next page' }).click();
    await expect(page).toHaveURL(/\/users\?cursor=.+/);
    await expect(items).toHaveCount(3);
    await expect(items.first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Next page' })).toHaveCount(0);

    await page.getByRole('link', { name: 'Newest users' }).click();
    await expect(page).toHaveURL('/users');
    await expect(items).toHaveCount(20);
  });
});

test('a client navigation shows that it is loading', async ({ page, gateway }) => {
  gateway.directory = crowd(23);
  await page.goto('/users');
  gateway.delayMs = 1500;
  await page.getByRole('link', { name: 'Next page' }).click();

  await expect(page.getByRole('status').filter({ hasText: 'Loading users' })).toBeVisible();
  await expect(page.getByRole('main').getByRole('listitem')).toHaveCount(3);
});

test('an empty directory invites the visitor to sign up', async ({ page, gateway }) => {
  gateway.directory = [];
  await page.goto('/users');

  await expect(page.getByRole('main')).toContainText('No users yet');
  await page.getByRole('main').getByRole('link', { name: 'Create account' }).click();
  await expect(page).toHaveURL('/signup');
});

const badQueries = [
  { query: 'cursor=nonsense', calls: 1 },
  { query: 'cursor=', calls: 0 },
  { query: 'cursor=a&cursor=b', calls: 0 },
  { query: `cursor=${'a'.repeat(129)}`, calls: 0 },
];

for (const { query, calls } of badQueries) {
  test(`?${query.slice(0, 24)} explains itself`, async ({ page, gateway }) => {
    const response = await page.goto(`/users?${query}`);

    expect(response?.status()).toBe(200);
    await expect(page.getByRole('alert').filter({ hasText: 'not valid' })).toBeVisible();
    expect(gateway.requests).toHaveLength(calls);
    await page.getByRole('link', { name: 'Newest users' }).click();
    await expect(page.getByRole('main')).toContainText(ada.name);
  });
}

test('an unreachable gateway offers a retry of the same page', async ({ page, gateway }) => {
  gateway.directory = crowd(23);
  await page.goto('/users');
  const next = await page.getByRole('link', { name: 'Next page' }).getAttribute('href');
  gateway.down = true;
  await page.goto(next ?? '');

  await expect(page.getByRole('alert').filter({ hasText: 'could not load' })).toBeVisible();
  const retry = page.getByRole('link', { name: 'Try again' });
  await expect(retry).toHaveAttribute('href', next ?? '');
  gateway.down = false;
  await retry.click();
  await expect(page.getByRole('main').getByRole('listitem')).toHaveCount(3);
});

test('rate limiting is explained', async ({ page, gateway }) => {
  gateway.failures.push('rate_limited');
  await page.goto('/users');

  await expect(page.getByRole('main')).toContainText('Try again in 30 seconds');
});
