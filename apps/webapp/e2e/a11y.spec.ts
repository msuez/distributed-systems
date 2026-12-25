import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { crowd } from './crowd.ts';
import { expect, signInAsAda, test } from './fixtures.ts';
import { registered } from './registration.ts';

const widths = [375, 768, 1440];
const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

const audit = async (page: Page) => {
  // A streamed page can show its content an instant before React places the title.
  await expect(page).toHaveTitle(/Distributed Systems/);
  const { violations } = await new AxeBuilder({ page }).withTags(tags).analyze();
  expect(violations.map(({ id, nodes }) => `${id}: ${nodes[0]?.target}`)).toEqual([]);
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBe(0);
};

for (const theme of ['dark', 'light']) {
  for (const path of ['/', '/signin?registered=1', '/signup', '/dashboard', '/users']) {
    test(`${path} is accessible and fits in ${theme}`, async ({
      page,
      context,
      baseURL,
      gateway,
    }) => {
      await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
      if (path === '/dashboard') await signInAsAda(page);
      if (path === '/users') gateway.directory = crowd(23);
      await page.goto(path);
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await audit(page);
      }
    });
  }

  test(`error states and the menu are accessible in ${theme}`, async ({
    page,
    context,
    baseURL,
    gateway,
  }) => {
    await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
    await page.setViewportSize({ width: 375, height: 900 });
    await page.goto('/signup');
    await page.getByRole('button', { name: 'Create account' }).click();
    await expect(page.getByLabel('Name')).toBeFocused();
    await audit(page);

    await signInAsAda(page);
    await page.getByRole('button', { name: 'Open navigation' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await audit(page);

    gateway.down = true;
    await page.goto('/dashboard');
    await expect(page.getByRole('link', { name: 'Try again' })).toBeVisible();
    await audit(page);
  });
}

for (const theme of ['dark', 'light']) {
  test(`the states of /users are accessible in ${theme}`, async ({
    page,
    context,
    baseURL,
    gateway,
  }) => {
    await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
    const states = [
      { path: '/users', text: 'No users yet', arrange: () => (gateway.directory = []) },
      { path: '/users?cursor=nonsense', text: 'link is not valid', arrange: () => {} },
      { path: '/users', text: 'could not load', arrange: () => (gateway.down = true) },
    ];
    for (const { path, text, arrange } of states) {
      arrange();
      await page.goto(path);
      await expect(page.getByRole('main')).toContainText(text);
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await audit(page);
      }
    }

    gateway.down = false;
    gateway.directory = crowd(3);
    await page.goto('/');
    gateway.delayMs = 2000;
    await page.getByRole('banner').getByRole('link', { name: 'Users' }).click();
    await expect(page.getByRole('status').filter({ hasText: 'Loading users' })).toBeVisible();
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 });
      await audit(page);
    }
  });
}

for (const theme of ['dark', 'light']) {
  test(`the states of /signup/[id] are accessible in ${theme}`, async ({
    page,
    context,
    baseURL,
    gateway,
  }) => {
    await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
    const states = [
      { text: 'Setting up your account', status: 'pending', query: '' },
      { text: 'cannot check right now', status: 'pending', query: '', down: true },
      { text: 'Still working on it', status: 'pending', query: '?check=18' },
      { text: 'Your account is ready', status: 'active', query: '' },
      { text: 'No account was created', status: 'rejected', query: '' },
      { text: 'could not find that registration', status: 'pending', query: '-unknown' },
    ] as const;
    for (const state of states) {
      const path = registered(gateway, state.status);
      gateway.down = 'down' in state;
      await page.goto(`${path}${state.query}`);
      await expect(page.getByRole('main')).toContainText(state.text);
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await audit(page);
      }
    }
  });
}
