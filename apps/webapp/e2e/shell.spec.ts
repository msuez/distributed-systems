import { expect, signInAsAda, test } from './fixtures.ts';

test('the navigation opens from a hamburger on small screens', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await signInAsAda(page);
  const hamburger = page.getByRole('button', { name: 'Open navigation' });
  const dialog = page.getByRole('dialog', { name: 'Navigation' });
  await expect(page.getByRole('navigation')).toHaveCount(0);

  await hamburger.click();
  await expect(dialog).toBeVisible();
  for (let step = 0; step < 6; step++) {
    await page.keyboard.press('Tab');
    await expect
      .poll(() => dialog.evaluate((node) => node.contains(document.activeElement)))
      .toBe(true);
  }
  await page.keyboard.press('Escape');
  await expect(dialog).toBeHidden();
  await expect(hamburger).toBeFocused();

  await hamburger.click();
  await dialog.getByRole('link', { name: 'Dashboard' }).click();
  await expect(dialog).toBeHidden();
});

test('large screens have a fixed sidebar instead', async ({ page }) => {
  await signInAsAda(page);
  await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Open navigation' })).toBeHidden();
});

test('the theme is dark by default and one click persists light', async ({ page }) => {
  const html = page.locator('html');
  await page.goto('/');
  await expect(html).toHaveClass(/\bdark\b/);

  await page.getByRole('button', { name: 'Switch to light theme' }).click();
  await expect(html).not.toHaveClass(/\bdark\b/);

  const response = await page.goto('/signin');
  expect(await response?.text()).not.toMatch(/<html[^>]*class="[^"]*\bdark\b/);
  await signInAsAda(page);
  await expect(html).not.toHaveClass(/\bdark\b/);

  await page.getByRole('button', { name: 'Switch to dark theme' }).click();
  await page.reload();
  await expect(html).toHaveClass(/\bdark\b/);
});
