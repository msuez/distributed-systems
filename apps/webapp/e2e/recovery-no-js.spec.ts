import { ada, alertWith, expect, test } from './fixtures.ts';
import {
  askFor,
  choose,
  emailedLink,
  keysOf,
  link,
  recoveries,
  resets,
  sent,
} from './recovery-helpers.ts';

test.use({ javaScriptEnabled: false });

test('a link can be requested without JavaScript', async ({ page, gateway }) => {
  gateway.failures.push('service_unavailable');
  await askFor(page, ada.email);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await expect(page.getByLabel('Email')).toHaveValue(ada.email);
  await page.getByRole('button', { name: 'Send link' }).click();

  await expect(page.getByRole('status')).toContainText(sent);
  expect(keysOf(recoveries(gateway))[0]).toMatch(/^[A-Za-z0-9_-]{16,128}$/);
  expect(new Set(keysOf(recoveries(gateway))).size).toBe(1);
});

test('the password can be changed without JavaScript', async ({
  page,
  context,
  gateway,
  baseURL,
}) => {
  await context.addCookies([{ name: 'session', value: 'stale', url: baseURL }]);
  gateway.failures.push('service_unavailable');
  await page.goto(emailedLink(gateway));
  await choose(page);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  await expect(page).toHaveURL(link);
  await choose(page);

  await expect(page).toHaveURL('/signin?reset=1');
  await expect(page.getByRole('status')).toContainText('Your password was changed');
  expect((await context.cookies()).filter(({ name }) => name === 'session')).toHaveLength(0);
  expect(new Set(keysOf(resets(gateway))).size).toBe(1);
});

test('an unknown token is reported without JavaScript', async ({ page }) => {
  await page.goto(link);
  await choose(page);

  await expect(page.getByRole('heading', { level: 1 })).toHaveText('This link is no longer valid');
});
