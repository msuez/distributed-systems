import { audit, widths } from './audit.ts';
import { ada, expect, signInAsAda, test } from './fixtures.ts';
import { askFor, choose, emailedLink, link, sent } from './recovery-helpers.ts';

for (const theme of ['dark', 'light']) {
  test(`password recovery is accessible and fits in ${theme}`, async ({
    page,
    context,
    baseURL,
    gateway,
  }) => {
    await context.addCookies([{ name: 'theme', value: theme, url: baseURL }]);
    const check = async (name: string) => {
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await audit(page);
        const shots = process.env.SHOTS_DIR;
        if (shots) await page.screenshot({ path: `${shots}/${name}-${theme}-${width}.png` });
      }
    };

    await page.goto('/signin?reset=1');
    await check('signin-reset');
    await page.goto('/recovery');
    await check('recovery');
    await askFor(page, ada.email);
    await expect(page.getByRole('status')).toContainText(sent);
    await check('recovery-sent');
    await page.goto(emailedLink(gateway));
    await check('password');
    await choose(page, 'short');
    await expect(page.getByLabel('New password')).toBeFocused();
    await check('password-error');
    await page.goto('/settings/password');
    await check('password-invalid');
    gateway.links.clear();
    await page.goto(link);
    gateway.failures.push('service_unavailable');
    await choose(page);
    await expect(page.getByRole('alert').filter({ hasText: 'unavailable' })).toBeVisible();
    await check('password-unavailable');
    await signInAsAda(page);
    await page.goto('/settings');
    await check('settings');
    await page.getByRole('button', { name: 'Change password' }).click();
    await expect(page.getByRole('status')).toContainText(sent);
    await check('settings-sent');
  });
}

test('the whole flow works from the keyboard', async ({ page, gateway }) => {
  await page.goto(emailedLink(gateway));
  const field = page.getByLabel('New password');
  for (let step = 0; step < 8; step++) {
    await page.keyboard.press('Tab');
    if (await field.evaluate((node) => node === document.activeElement)) break;
  }
  await expect(field).toBeFocused();
  await page.keyboard.type('a-brand-new-password');
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL('/signin?reset=1');
});
