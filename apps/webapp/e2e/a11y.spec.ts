import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { expect, signInAsAda, test } from './fixtures.ts';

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
  for (const path of ['/', '/signin?registered=1', '/signup', '/dashboard']) {
    test(`${path} is accessible and fits in ${theme}`, async ({ page, context, baseURL }) => {
      await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
      if (path === '/dashboard') await signInAsAda(page);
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
