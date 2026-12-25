import { ada, alertWith, expect, signIn, signInAsAda, test } from './fixtures.ts';
import { choose, emailedLink, keysOf, link, password, resets, token } from './recovery-helpers.ts';

const gone = 'This link is no longer valid';

test('choosing a password ends the session and returns to sign-in', async ({
  page,
  context,
  gateway,
}) => {
  await signInAsAda(page);
  await page.goto(emailedLink(gateway));
  await expect(page).toHaveURL(link);
  await choose(page);

  await expect(page).toHaveURL('/signin?reset=1');
  await expect(page.getByRole('status')).toContainText('Your password was changed');
  expect((await context.cookies()).filter(({ name }) => name === 'session')).toHaveLength(0);
  expect(resets(gateway).map(({ path }) => path)).toEqual([`/auth/recovery/${token}`]);
  await signIn(page, password);
  await expect(page).toHaveURL('/dashboard');
});

for (const query of ['', '?token=', '?token=short', `?token=${token}&token=${token}`]) {
  test(`/settings/password${query} is not a usable link`, async ({ page, gateway }) => {
    await page.goto(`/settings/password${query}`);
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(gone);
    await page.getByRole('link', { name: 'Ask for a new link' }).click();
    await expect(page).toHaveURL('/recovery');
    expect(resets(gateway)).toHaveLength(0);
  });
}

test('a token the gateway does not know is reported', async ({ page, gateway }) => {
  await page.goto(link);
  await choose(page);

  await expect(page.getByRole('heading', { level: 1 })).toHaveText(gone);
  await expect(page.getByRole('heading', { level: 1 })).toBeFocused();
  await expect(page.getByLabel('New password')).toHaveCount(0);
  expect(resets(gateway)).toHaveLength(1);
});

test('a short password is described and never sent', async ({ page, gateway }) => {
  await page.goto(emailedLink(gateway));
  await choose(page, 'short');

  await expect(page.getByLabel('New password')).toBeFocused();
  await expect(page.getByLabel('New password')).toHaveAccessibleDescription(/at least 10/);
  expect(resets(gateway)).toHaveLength(0);
});

test('failures are explained, keep the session and reuse the key', async ({
  page,
  context,
  gateway,
}) => {
  await signInAsAda(page);
  await page.goto(emailedLink(gateway));
  gateway.failures.push('rate_limited', 'service_unavailable');
  await choose(page);
  await expect(alertWith(page, 'Try again in 30 seconds')).toBeFocused();
  await expect(page.getByLabel('New password')).toHaveValue('');
  await choose(page);
  await expect(alertWith(page, 'unavailable')).toBeVisible();
  expect((await context.cookies()).some(({ name }) => name === 'session')).toBe(true);
  await choose(page);

  await expect(page).toHaveURL('/signin?reset=1');
  expect(new Set(keysOf(resets(gateway))).size).toBe(1);
  expect(resets(gateway)).toHaveLength(3);
  expect(gateway.users.get(ada.email)?.password).toBe(password);
});

test('the token page keeps the link to itself', async ({ page, gateway, baseURL }) => {
  const origins = new Set<string>();
  const referrers: string[] = [];
  page.on('request', async (request) => {
    origins.add(new URL(request.url()).origin);
    referrers.push((await request.allHeaders()).referer ?? '');
  });
  const response = await page.goto(emailedLink(gateway), { waitUntil: 'networkidle' });
  const headers = response?.headers() ?? {};

  expect(headers['referrer-policy']).toBe('no-referrer');
  expect(headers['cache-control']).toContain('no-store');
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', /noindex/);
  expect([...origins]).toEqual([baseURL]);
  expect(referrers.join('')).toBe('');
  const stored = await page.evaluate(() =>
    JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie]),
  );
  expect(stored).not.toContain(token);
});
