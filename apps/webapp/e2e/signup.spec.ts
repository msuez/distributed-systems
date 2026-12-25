import type { Page } from '@playwright/test';
import { ada, alertWith, expect, test } from './fixtures.ts';
import { signups, statusPage } from './registration.ts';

const fill = async (page: Page, email = 'grace@example.com') => {
  await page.goto('/signup');
  await page.getByLabel('Name').fill('Grace Hopper');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password').fill('a-long-password');
};
const submit = (page: Page) => page.getByRole('button', { name: /Creat/ }).click();
const retype = (page: Page) => page.getByLabel('Password').fill('a-long-password');

test('invalid fields are described inline and the first one is focused', async ({
  page,
  gateway,
}) => {
  await page.goto('/signup');
  await page.getByLabel('Name').fill('Grace');
  await submit(page);

  const email = page.getByLabel('Email');
  await expect(email).toBeFocused();
  await expect(email).toHaveAttribute('aria-invalid', 'true');
  await expect(email).toHaveAccessibleDescription('Enter your email address.');
  await expect(page.getByLabel('Password')).toHaveAccessibleDescription(/at least 10/);
  await expect(page.getByLabel('Name')).toHaveValue('Grace');
  expect(signups(gateway)).toHaveLength(0);
});

test('a retry after 503 reuses the idempotency key', async ({ page, gateway }) => {
  gateway.failures.push('service_unavailable');
  await fill(page);
  await submit(page);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await expect(page.getByLabel('Name')).toHaveValue('Grace Hopper');
  await expect(page.getByLabel('Email')).toHaveValue('grace@example.com');

  await retype(page);
  await submit(page);
  await expect(page).toHaveURL(statusPage);
  const [first, second] = signups(gateway).map(({ headers }) => headers['idempotency-key']);
  expect(second).toBe(first);
});

test('a final failure and edited values each get a new key', async ({ page, gateway }) => {
  await fill(page, ada.email);
  await submit(page);
  await expect(alertWith(page, 'already exists')).toBeVisible();
  await retype(page);
  await submit(page);
  await expect.poll(() => signups(gateway).length).toBe(2);
  await expect(page.getByRole('button', { name: 'Create account' })).toBeEnabled();

  gateway.failures.push('service_unavailable');
  await page.getByLabel('Email').fill('new@example.com');
  await retype(page);
  await submit(page);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await page.getByLabel('Name').fill('Grace B. Hopper');
  await retype(page);
  await submit(page);
  await expect(page).toHaveURL(statusPage);

  const keys = signups(gateway).map(({ headers }) => headers['idempotency-key']);
  expect(new Set(keys).size).toBe(4);
});

test('a pending submission disables the button and is sent once', async ({ page, gateway }) => {
  gateway.delayMs = 600;
  await fill(page);
  await page.getByRole('button', { name: 'Create account' }).dblclick();

  await expect(page.getByRole('button', { name: /Creating/ })).toBeDisabled();
  await expect(page).toHaveURL(statusPage);
  expect(signups(gateway)).toHaveLength(1);
});

test('rate limiting is explained', async ({ page, gateway }) => {
  gateway.failures.push('rate_limited');
  await fill(page);
  await submit(page);
  await expect(alertWith(page, 'Try again in 30 seconds')).toBeVisible();
});

test('a network error between browser and app keeps the form and the key', async ({
  page,
  gateway,
}) => {
  await fill(page);
  await page.route('**/signup', (route) =>
    route.request().method() === 'POST' ? route.abort() : route.continue(),
  );
  await submit(page);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await expect(page.getByLabel('Email')).toHaveValue('grace@example.com');

  await page.unroute('**/signup');
  await retype(page);
  await submit(page);
  await expect(page).toHaveURL(statusPage);
  expect(signups(gateway)).toHaveLength(1);
});
