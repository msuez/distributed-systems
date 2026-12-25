import { expect, type Page, test } from '@playwright/test';
import { emailsTo } from './mailbox.ts';

const signIn = async (page: Page, email: string, password: string) => {
  await page.goto('/signin');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
};

test('a person signs up, signs in, changes the password and signs in again', async ({
  page,
  browser,
}, { project }) => {
  const id = `${project.name} ${Date.now().toString(36)}`;
  const name = `Journey ${id}`;
  const email = `${id.replace(' ', '.')}@example.com`;
  const [first, second] = [`first-${crypto.randomUUID()}`, `second-${crypto.randomUUID()}`];

  await page.goto('/');
  await expect(page.locator('html')).toHaveClass(/dark/);
  await page.goto('/signup');
  await page.getByLabel('Name').fill(name);
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password', { exact: true }).fill(first);
  await page.getByRole('main').getByRole('button').last().click();
  await expect(page.getByRole('heading', { name: 'Your account is ready' })).toBeVisible();
  await expect.poll(() => emailsTo(name).length).toBeGreaterThan(0);

  await page.goto('/users');
  await expect(page.getByRole('main')).toContainText(name);
  await expect(page.getByRole('main')).not.toContainText(email);

  await signIn(page, email, first);
  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByRole('main')).toContainText(email);

  await page.goto('/settings');
  await page.getByRole('main').getByRole('button').click();
  const link = () =>
    emailsTo(name)
      .map((text) => /http\S+token=\S+/.exec(text)?.[0])
      .find(Boolean);
  await expect.poll(link).toBeTruthy();

  // Another browser, as when the email is opened on another device.
  const elsewhere = await (await browser.newContext()).newPage();
  await elsewhere.goto(link() ?? '');
  await elsewhere.getByLabel('New password').fill(second);
  await elsewhere.getByRole('button', { name: 'Change password' }).click();
  await expect(elsewhere).toHaveURL(/\/signin/);

  await page.goto('/dashboard');
  await expect(page, 'the old session ended').toHaveURL(/\/signin/);
  await signIn(page, email, first);
  await expect(page.getByRole('main').getByRole('alert')).toBeVisible();
  await signIn(page, email, second);
  await expect(page).toHaveURL(/\/dashboard$/);
});
