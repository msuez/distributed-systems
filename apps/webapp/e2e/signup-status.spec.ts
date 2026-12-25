import type { Page } from '@playwright/test';
import { ada, expect, test } from './fixtures.ts';
import { email, register, registered, signups, statusChecks, statusPage } from './registration.ts';

const heading = (page: Page, name: string) => page.getByRole('heading', { level: 1, name });

test('a pending registration turns ready by itself and leads to signing in', async ({
  page,
  gateway,
}) => {
  await register(page);
  await expect(page).toHaveURL(statusPage);
  await expect(heading(page, 'Setting up your account')).toBeVisible();
  await expect.poll(() => statusChecks(gateway).length).toBeGreaterThan(1);
  await expect(page.locator('body')).not.toContainText(email);

  gateway.settle(email, 'active');
  await expect(page.getByRole('status')).toContainText('Your account is ready');
  await page.getByRole('link', { name: 'Sign in' }).last().click();
  await expect(page).toHaveURL('/signin?registered=1');
  await expect(page.getByRole('status')).toContainText('Your account is ready');
});

test('a rejected registration says so without inventing a reason', async ({ page, gateway }) => {
  await register(page);
  await expect(page).toHaveURL(statusPage);
  gateway.settle(email, 'rejected');

  await expect(heading(page, 'We could not complete your registration')).toBeVisible();
  await expect(page.getByRole('status')).toContainText('No account was created');
  await expect(page.getByRole('status')).toContainText('same email again');
  await page.getByRole('main').getByRole('link', { name: 'Create account' }).click();
  await expect(page).toHaveURL('/signup');
});

test('an immediate answer skips the wait', async ({ page, gateway }) => {
  gateway.signupStatus = 'active';
  await register(page);
  await expect(page).toHaveURL('/signin?registered=1');
  expect(statusChecks(gateway)).toHaveLength(0);

  gateway.signupStatus = 'rejected';
  gateway.users.delete(email);
  await register(page);
  await expect(heading(page, 'We could not complete your registration')).toBeVisible();
});

test('a replayed signup lands on the same page', async ({ page }) => {
  let first = '';
  await page.goto('/signup');
  await page.getByLabel('Name').fill('Grace Hopper');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password').fill('a-long-password');
  // The registration reaches the gateway, but the browser never gets the answer.
  await page.route('**/signup', async (route) => {
    if (route.request().method() !== 'POST') return route.continue();
    const response = await route.fetch({ maxRedirects: 0 });
    first = response.headers()['x-action-redirect']?.split(';')[0] ?? '';
    await route.abort();
  });
  await page.getByRole('button', { name: 'Create account' }).click();
  await expect(page.getByLabel('Email')).toHaveValue(email);
  await expect.poll(() => first).toMatch(statusPage);

  await page.unroute('**/signup');
  await page.getByLabel('Password').fill('a-long-password');
  await page.getByRole('button', { name: 'Create account' }).click();
  await expect(page).toHaveURL(first);
});

for (const code of ['service_unavailable', 'rate_limited']) {
  test(`${code} keeps the wait and the page`, async ({ page, gateway }) => {
    const path = registered(gateway, 'pending');
    gateway.failures.push(code);
    await page.goto(path);
    await expect(page.getByRole('status')).toContainText('We cannot check right now');
    await expect(heading(page, 'Setting up your account')).toBeVisible();
    await expect(page).toHaveURL(path);
  });
}

test('it recovers when the gateway answers again', async ({ page, gateway }) => {
  const path = registered(gateway, 'pending');
  await page.goto(path);
  gateway.down = true;
  await expect(page.getByRole('status')).toContainText('We cannot check right now');
  gateway.down = false;
  gateway.settle(email, 'active');
  await expect(heading(page, 'Your account is ready')).toBeVisible();
});

test('unknown and malformed ids are not found', async ({ page, gateway }) => {
  for (const id of ['00000000-0000-4000-8000-000000000000', 'nonsense']) {
    const response = await page.goto(`/signup/${id}`);
    expect(response?.status()).toBe(404);
    await expect(heading(page, 'We could not find that registration')).toBeVisible();
  }
  expect(signups(gateway)).toHaveLength(0);
  expect(gateway.requests.map(({ path }) => path)).not.toContain('/users/nonsense');
});

test('the status the browser gets holds nothing but the state', async ({ page }) => {
  const response = await page.request.get(`/signup/${ada.id}/status`);
  expect(response.headers()['cache-control']).toBe('no-store');
  expect(await response.json()).toEqual({ state: 'active' });
});
