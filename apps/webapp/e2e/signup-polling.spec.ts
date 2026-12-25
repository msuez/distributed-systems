import type { Page, Request } from '@playwright/test';
import { expect, test } from './fixtures.ts';
import { email, registered, statusChecks } from './registration.ts';

const show = (page: Page, visibility: 'visible' | 'hidden') =>
  page.evaluate((value) => {
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => value });
    document.dispatchEvent(new Event('visibilitychange'));
  }, visibility);

test('the browser asks the app, one request at a time', async ({ page, gateway, baseURL }) => {
  const urls: string[] = [];
  let inFlight = 0;
  let most = 0;
  // Next prefetches links with fetch too; only the status checks count.
  const isCheck = (request: Request) => request.url().endsWith('/status');
  page.on('request', (request) => {
    expect(new URL(request.url()).origin).toBe(baseURL);
    if (!isCheck(request)) return;
    urls.push(request.url());
    most = Math.max(most, ++inFlight);
  });
  page.on('requestfinished', (request) => {
    if (isCheck(request)) inFlight--;
  });
  const path = registered(gateway, 'pending');
  await page.goto(path);
  gateway.delayMs = 1500;
  await expect.poll(() => urls.length, { timeout: 15_000 }).toBeGreaterThan(2);
  expect(most).toBe(1);
  expect(new Set(urls)).toEqual(new Set([`${baseURL}${path}/status`]));
});

test('a hidden tab stops asking until it is visible again', async ({ page, gateway }) => {
  await page.goto(registered(gateway, 'pending'));
  await expect.poll(() => statusChecks(gateway).length).toBeGreaterThan(1);
  await show(page, 'hidden');
  await page.waitForTimeout(500);
  const before = statusChecks(gateway).length;
  await page.waitForTimeout(2500);
  expect(statusChecks(gateway)).toHaveLength(before);

  await show(page, 'visible');
  await expect.poll(() => statusChecks(gateway).length).toBeGreaterThan(before);
});

test('it stops after about 90 seconds and can check again', async ({ page, gateway }) => {
  await page.clock.install();
  await page.goto(registered(gateway, 'pending'));
  await expect.poll(() => statusChecks(gateway).length).toBe(1);
  await expect(async () => {
    await page.clock.fastForward(95_000);
    await expect(page.getByRole('status')).toContainText('Still working on it', { timeout: 500 });
  }).toPass();
  const before = statusChecks(gateway).length;
  await page.clock.fastForward(60_000);
  expect(statusChecks(gateway)).toHaveLength(before);

  gateway.settle(email, 'active');
  await page.getByRole('link', { name: 'Check again' }).press('Enter');
  await expect(page.getByRole('heading', { name: 'Your account is ready' })).toBeFocused();
});

test.describe('without JavaScript', () => {
  test.use({ javaScriptEnabled: false });

  test('the page still progresses', async ({ page, gateway }) => {
    await page.goto(registered(gateway, 'pending'));
    await expect(page.getByRole('heading', { name: 'Setting up your account' })).toBeVisible();
    gateway.settle(email, 'active');
    await expect(page.getByRole('heading', { name: 'Your account is ready' })).toBeVisible({
      timeout: 15_000,
    });
  });

  test('it stops refreshing and offers to check again', async ({ page, gateway }) => {
    const path = registered(gateway, 'pending');
    await page.goto(`${path}?check=18`);
    await expect(page.getByRole('heading', { name: 'Still working on it' })).toBeVisible();
    await expect(page.locator('meta[http-equiv="refresh"]')).toHaveCount(0);
    gateway.settle(email, 'active');
    await page.getByRole('link', { name: 'Check again' }).click();
    await expect(page.getByRole('heading', { name: 'Your account is ready' })).toBeVisible();
  });
});
