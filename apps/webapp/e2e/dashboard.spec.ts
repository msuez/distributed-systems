import { alertWith, expect, outdateActions, signInAsAda, test } from './fixtures.ts';

test('the dashboard needs a session', async ({ page, gateway }) => {
  const response = await page.goto('/dashboard');
  await expect(page).toHaveURL('/signin');
  expect(response?.request().redirectedFrom()?.url()).toContain('/dashboard');
  expect(gateway.requests).toHaveLength(0);
});

test('a stale cookie lands on sign-in without looping', async ({ page, context, baseURL }) => {
  await context.addCookies([{ name: 'session', value: 'stale', url: baseURL }]);
  await page.goto('/dashboard');

  await expect(page).toHaveURL('/signin');
  await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
});

test('signing out deletes the cookie', async ({ page, context }) => {
  await signInAsAda(page);
  await page.getByRole('button', { name: 'Sign out' }).click();

  await expect(page).toHaveURL('/signin');
  expect((await context.cookies()).map(({ name }) => name)).not.toContain('session');
  await page.goto('/dashboard');
  await expect(page).toHaveURL('/signin');
});

test('a page from an older deploy can still sign out', async ({ page, context }) => {
  await signInAsAda(page);
  await outdateActions(page);
  await page.getByRole('button', { name: 'Sign out' }).click();

  await expect(page).toHaveURL('/signin');
  expect((await context.cookies()).map(({ name }) => name)).not.toContain('session');
});

test('another site cannot sign the visitor out', async ({ request }) => {
  const response = await request.post('/signout', {
    headers: { 'Sec-Fetch-Site': 'cross-site' },
    maxRedirects: 0,
  });
  expect(response.status()).toBe(403);
  expect(response.headers()).not.toHaveProperty('set-cookie');
});

test('an unreachable gateway offers a retry and keeps the session', async ({
  page,
  context,
  gateway,
}) => {
  await signInAsAda(page);
  gateway.down = true;
  await page.reload();

  await expect(alertWith(page, 'could not load your profile')).toBeVisible();
  await expect(page).toHaveURL('/dashboard');
  expect((await context.cookies()).map(({ name }) => name)).toContain('session');

  gateway.down = false;
  await page.getByRole('link', { name: 'Try again' }).click();
  await expect(page.getByRole('main')).toContainText('ada@example.com');
});

test('health and security headers', async ({ request, gateway }) => {
  const health = await request.get('/healthz');
  expect(health.status()).toBe(200);
  expect(gateway.requests).toHaveLength(0);
  expect(health.headers()).toMatchObject({
    'x-content-type-options': 'nosniff',
    'x-frame-options': 'DENY',
    'referrer-policy': 'no-referrer',
  });
  expect(health.headers()).not.toHaveProperty('x-powered-by');
});
