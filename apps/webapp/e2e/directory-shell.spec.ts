import { expect, signInAsAda, test } from './fixtures.ts';

test('the home page and the header link here without fetching early', async ({ page, gateway }) => {
  await page.goto('/', { waitUntil: 'networkidle' });
  expect(gateway.requests).toHaveLength(0);
  await page.getByRole('main').getByRole('link', { name: 'Browse users' }).click();
  await expect(page).toHaveURL('/users');

  const header = page.getByRole('banner').getByRole('link', { name: 'Users' });
  await expect(header).toHaveAttribute('aria-current', 'page');
});

test('the dashboard sidebar links here', async ({ page }) => {
  await signInAsAda(page);
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Users' }).click();
  await expect(page).toHaveURL('/users');
});

test('the public header stays on one line on narrow screens', async ({ page }) => {
  for (const width of [320, 375]) {
    await page.setViewportSize({ width, height: 700 });
    await page.goto('/users');
    const banner = page.getByRole('banner');
    const boxes = await Promise.all(
      [
        banner.getByRole('link', { name: 'Distributed Systems' }),
        banner.getByRole('link', { name: 'Users' }),
        banner.getByRole('button', { name: /theme/ }),
      ].map(async (locator) => (await locator.boundingBox()) ?? { x: 0, y: 0, width: 999 }),
    );
    const [brand, link, toggle] = boxes;
    expect(brand && link && brand.x + brand.width <= link.x).toBe(true);
    expect(toggle && toggle.x + toggle.width <= width).toBe(true);
  }
});

test('the list starts at the top of the page', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/users');

  const box = await page.getByRole('heading', { level: 1 }).boundingBox();
  expect(box?.y).toBeLessThan(150);
});

test('a signed-in visitor can go back to the dashboard', async ({ page }) => {
  await signInAsAda(page);
  await page.getByRole('link', { name: 'Users' }).click();
  await expect(page).toHaveURL('/users');

  await page.getByRole('link', { name: 'Distributed Systems' }).click();
  await expect(page).toHaveURL('/dashboard');
});
