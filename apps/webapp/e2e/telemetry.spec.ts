import { expect, type Page, test } from '@playwright/test';
import { person, tokens } from '../../api-gateway/src/testing/fake-auth.ts';
import { choose } from './recovery-helpers.ts';
import { startTelemetryStack } from './telemetry-stack.ts';

let stack: Awaited<ReturnType<typeof startTelemetryStack>>;

test.describe.configure({ mode: 'serial' });
test.beforeAll(async () => {
  stack = await startTelemetryStack();
});
test.afterAll(() => stack.stop());

const spans = () => stack.receiver.spans();
const secrets = [person.name, person.email, person.password, 'a-wrong-password'];
const expectNoSecrets = () => {
  const exported = stack.receiver.text();
  for (const secret of [...secrets, ...Object.values(tokens)]) {
    expect(exported).not.toContain(secret);
    expect(exported).not.toContain(encodeURIComponent(secret));
  }
  expect(exported).not.toContain('token=');
};
/** Resolves once both processes have exported a span of each name. */
const exported = (...names: string[]) =>
  expect
    .poll(() => names.filter((name) => !spans().some((s) => s.name === name)), { timeout: 15_000 })
    .toEqual([]);

const signIn = async (page: Page, password: string) => {
  await page.goto(`${stack.url}/signin`);
  await page.getByLabel('Email').fill(person.email);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
};

test('one trace goes from the page action to the gateway', async ({ page }) => {
  await signIn(page, person.password);
  await expect(page).toHaveURL(`${stack.url}/dashboard`);
  await expect(page.getByText(person.email)).toBeVisible();
  await exported('POST /signin', 'POST /auth/signin', 'auth.v1.AuthService/Signin');

  const rpc = spans().find((s) => s.name === 'auth.v1.AuthService/Signin');
  const chain = [rpc];
  for (let span = rpc; span?.parentSpanId; ) {
    const parent = spans().find((s) => s.spanId === span?.parentSpanId);
    chain.push(parent);
    span = parent;
  }
  const described = chain.map((s) => `${s?.resource['service.name']} ${s?.kind} ${s?.name}`);
  expect(described.slice(0, 3)).toEqual([
    'api-gateway 3 auth.v1.AuthService/Signin',
    'api-gateway 2 POST /auth/signin',
    'webapp 3 POST /auth/signin',
  ]);
  expect(described.at(-1)).toBe('webapp 2 POST /signin');
  expect(new Set(chain.map((s) => s?.traceId)).size).toBe(1);
  expectNoSecrets();
});

test('nothing personal leaves on failure, signup or recovery', async ({ page }) => {
  await signIn(page, 'a-wrong-password');
  await expect(page.getByRole('alert').first()).toBeVisible();
  await page.goto(`${stack.url}/signup`);
  await page.getByLabel('Name').fill(person.name);
  await page.getByLabel('Email').fill(person.email);
  await page.getByLabel('Password').fill(person.password);
  await page.getByRole('button', { name: 'Create account' }).click();
  await expect(page).toHaveURL(/\/signup\/[0-9a-f-]{36}$/);
  await page.goto(`${stack.url}/signup/${encodeURIComponent(person.email)}`);
  await page.goto(`${stack.url}/recovery`);
  await page.getByLabel('Email').fill(person.email);
  await page.getByRole('button', { name: 'Send link' }).click();
  await expect(page.getByText('If an account uses that address')).toBeVisible();
  await exported('POST /auth/signup', 'POST /auth/recovery', 'GET /signup/[id]');
  expectNoSecrets();
});

test('the rescue token leaves in no signal: page, 404 and 400', async ({ page, request }) => {
  const open = (token: string) => page.goto(`${stack.url}/settings/password?token=${token}`);
  await open(tokens.refused);
  await choose(page, person.password);
  await expect(page.getByRole('alert').first()).toContainText(/./);
  await open(tokens.unknown);
  await choose(page, person.password);
  await expect(page.getByRole('button', { name: 'Change password' })).toBeHidden();
  await open(tokens.good);
  await choose(page, person.password);
  await expect(page).toHaveURL(`${stack.url}/signin?reset=1`);
  // Addresses no route serves, which Next still writes into its spans.
  for (const path of [`/settings/password/${tokens.good}`, `/nowhere?token=${tokens.good}`]) {
    expect((await request.get(`${stack.url}${path}`)).status()).toBe(404);
  }
  await exported(
    'POST /settings/password',
    'POST /auth/recovery/{rescue_token}',
    'GET /_not-found',
  );
  await expect
    .poll(() => spans().filter((s) => s.name === 'POST /auth/recovery/{rescue_token}').length)
    .toBeGreaterThanOrEqual(6);
  expectNoSecrets();

  const statuses = stack.receiver
    .metrics()
    .filter((point) => point.name === 'http.server.request.duration')
    .map((point) => point.attributes['http.route']);
  expect(statuses).toContain('/settings/password');
});

test('health checks are not traced', async ({ request }) => {
  await request.get(`${stack.url}/healthz`);
  await request.get(`${stack.url}/recovery`);
  await exported('GET /recovery');
  expect(spans().filter((s) => s.name.includes('healthz'))).toEqual([]);
});
