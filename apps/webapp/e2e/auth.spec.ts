import { ada, alertWith, expect, outdateActions, signIn, signInAsAda, test } from './fixtures.ts';

test('signing up leads to sign-in with a confirmation', async ({ page, gateway }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'Create account' }).first().click();
  await page.getByLabel('Name').fill('Grace Hopper');
  await page.getByLabel('Email').fill('grace@example.com');
  await page.getByLabel('Password').fill('a-long-password');
  await page.getByRole('button', { name: 'Create account' }).click();

  await expect(page.getByRole('status')).toContainText('Setting up your account');
  gateway.settle('grace@example.com', 'active');
  await page.getByRole('link', { name: 'Sign in' }).last().click();
  await expect(page).toHaveURL('/signin?registered=1');
  await expect(page.getByRole('status')).toContainText('Your account is ready');
  expect(gateway.requests[0]?.headers['idempotency-key']).toMatch(/^[A-Za-z0-9_-]{16,128}$/);
});

test('signing in shows the profile and keeps the token out of the page', async ({
  page,
  context,
  gateway,
}) => {
  const origins = new Set<string>();
  page.on('request', (request) => origins.add(new URL(request.url()).origin));
  await signInAsAda(page);

  await expect(page.getByRole('heading', { level: 1 })).toContainText('Ada');
  const main = page.getByRole('main');
  for (const text of [ada.name, ada.email, 'Active', 'March 14, 2026']) {
    await expect(main).toContainText(text);
  }
  const [cookie] = (await context.cookies()).filter(({ name }) => name === 'session');
  expect(cookie).toMatchObject({ httpOnly: true, sameSite: 'Lax', path: '/' });
  expect(cookie?.expires).toBeGreaterThan(Date.now() / 1000);
  expect(await page.content()).not.toContain(cookie?.value);
  expect(origins.size).toBe(1);
  expect(gateway.requests.at(-1)?.path).toBe('/users/me');
});

test('a wrong password gets one generic message', async ({ page }) => {
  await signIn(page, 'not-the-password');

  await expect(alertWith(page, 'Incorrect email or password.')).toBeFocused();
  await expect(page.getByLabel('Email')).toHaveValue(ada.email);
  await expect(page.getByLabel('Password')).toHaveValue('');
  await expect(page).toHaveURL('/signin');
});

test('only the last X-Forwarded-For entry reaches the gateway', async ({ page, gateway }) => {
  await page.setExtraHTTPHeaders({ 'X-Forwarded-For': '6.6.6.6, 203.0.113.7' });
  await signInAsAda(page);

  const forwarded = gateway.requests.map(({ headers }) => headers['x-forwarded-for']);
  expect(new Set(forwarded)).toEqual(new Set(['203.0.113.7']));
});

test('a page from an older deploy asks for a reload', async ({ page }) => {
  await outdateActions(page);
  await signIn(page);

  await expect(alertWith(page, 'Reload the page')).toBeVisible();
});
