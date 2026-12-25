import { test as base, expect, type Page } from '@playwright/test';
import { startApp } from './app-server.ts';
import { startFakeGateway } from './fake-gateway.ts';
import { ada } from './fake-state.ts';

type Gateway = Awaited<ReturnType<typeof startFakeGateway>>;
type Stack = { gateway: Gateway; url: string };

export const test = base.extend<{ gateway: Gateway['state'] }, { stack: Stack }>({
  stack: [
    // biome-ignore lint/correctness/noEmptyPattern: Playwright reads fixture names from it
    async ({}, use) => {
      const gateway = await startFakeGateway();
      const app = await startApp(gateway.url);
      await use({ gateway, url: app.url });
      app.stop();
      await gateway.close();
    },
    { scope: 'worker' },
  ],
  baseURL: async ({ stack }, use) => use(stack.url),
  gateway: [
    async ({ stack }, use) => {
      stack.gateway.state.reset();
      await use(stack.gateway.state);
    },
    { auto: true },
  ],
});

export const signIn = async (page: Page, password = ada.password) => {
  await page.goto('/signin');
  await page.getByLabel('Email').fill(ada.email);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
};

export const signInAsAda = async (page: Page) => {
  await signIn(page);
  await expect(page).toHaveURL('/dashboard');
};

/** Server actions get new IDs in each build, so an open page calls ones the new build lacks. */
export const outdateActions = (page: Page) =>
  page.route('**', (route) => {
    const headers = route.request().headers();
    if (!headers['next-action']) return route.fallback();
    return route.continue({ headers: { ...headers, 'next-action': '0'.repeat(42) } });
  });

export const alertWith = (page: Page, text: string | RegExp) =>
  page.getByRole('alert').filter({ hasText: text });

export { ada, expect };
