import { ada, alertWith, expect, signInAsAda, test } from './fixtures.ts';
import { askFor, keysOf, recoveries, sent } from './recovery-helpers.ts';

test('sign-in links to recovery, which asks for a link once', async ({ page, gateway }) => {
  await page.goto('/signin');
  await page.getByRole('link', { name: 'Forgot your password?' }).click();
  await expect(page).toHaveURL('/recovery');
  await page.getByLabel('Email').fill(ada.email);
  await page.getByRole('button', { name: 'Send link' }).click();

  await expect(page.getByRole('status').filter({ hasText: sent })).toBeFocused();
  await expect(page.getByRole('main')).toContainText('15 minutes');
  await expect(page.getByRole('main')).toContainText('at most one every 5 minutes');
  expect(recoveries(gateway)).toHaveLength(1);
  expect(recoveries(gateway)[0]?.body).toEqual({ email: ada.email });
  expect(keysOf(recoveries(gateway))[0]).toMatch(/^[A-Za-z0-9_-]{16,128}$/);
});

test('the confirmation is the same for every address', async ({ page }) => {
  const texts: string[] = [];
  for (const email of [ada.email, 'nobody@example.com']) {
    await askFor(page, email);
    await expect(page.getByRole('status')).toContainText(sent);
    texts.push(await page.getByRole('main').innerText());
  }
  expect(texts[1]).toBe(texts[0]);
});

test('a malformed email is described and never sent', async ({ page, gateway }) => {
  await askFor(page, 'ada');

  await expect(page.getByLabel('Email')).toBeFocused();
  await expect(page.getByLabel('Email')).toHaveAccessibleDescription(/valid email/);
  expect(recoveries(gateway)).toHaveLength(0);
});

test('failures are explained and a resubmission reuses the key', async ({ page, gateway }) => {
  gateway.failures.push('rate_limited', 'service_unavailable');
  await askFor(page, ada.email);
  await expect(alertWith(page, 'Try again in 30 seconds')).toBeFocused();
  await expect(page.getByLabel('Email')).toHaveValue(ada.email);
  await page.getByRole('button', { name: 'Send link' }).click();
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await page.getByRole('button', { name: 'Send link' }).click();
  await expect(page.getByRole('status')).toContainText(sent);

  expect(recoveries(gateway)).toHaveLength(3);
  expect(new Set(keysOf(recoveries(gateway))).size).toBe(1);
});

test('settings sends the link to the address of the session', async ({ page, gateway }) => {
  await signInAsAda(page);
  await page
    .getByRole('navigation', { name: 'Main' })
    .getByRole('link', { name: 'Settings' })
    .click();
  await expect(page).toHaveURL('/settings');
  await expect(page.getByRole('main')).toContainText(ada.email);
  await expect(page.getByRole('main').locator('input[type="email"]')).toHaveCount(0);
  await page.getByRole('button', { name: 'Change password' }).click();

  await expect(page.getByRole('status')).toContainText(sent);
  expect(recoveries(gateway).map(({ body }) => body)).toEqual([{ email: ada.email }]);
  expect(keysOf(recoveries(gateway))[0]).toMatch(/^[A-Za-z0-9_-]{16,128}$/);
});

test('settings explains a failure and needs a session', async ({ page, gateway }) => {
  await page.goto('/settings');
  await expect(page).toHaveURL('/signin');
  await signInAsAda(page);
  await page.goto('/settings');
  gateway.failures.push('service_unavailable');
  await page.getByRole('button', { name: 'Change password' }).click();
  await expect(alertWith(page, 'unavailable')).toBeVisible();

  gateway.down = true;
  await page.goto('/settings');
  await expect(page.getByRole('link', { name: 'Try again' })).toHaveAttribute('href', '/settings');
});
