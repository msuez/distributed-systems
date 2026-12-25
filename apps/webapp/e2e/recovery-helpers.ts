// Helpers for password recovery.
import type { Page } from '@playwright/test';
import type { FakeState } from './fake-state.ts';
import { ada } from './fake-state.ts';

export const token = 'Ab0_-'.padEnd(43, 'x');
export const link = `/settings/password?token=${token}`;
export const sent = 'If an account uses that address';
export const password = 'a-brand-new-password';

export const emailedLink = (gateway: FakeState) => {
  const user = gateway.users.get(ada.email);
  if (user) gateway.links.set(token, user);
  return link;
};

export const recoveries = (gateway: FakeState) =>
  gateway.requests.filter(({ path }) => path === '/auth/recovery');

export const resets = (gateway: FakeState) =>
  gateway.requests.filter(({ path }) => path.startsWith('/auth/recovery/'));

export const keysOf = (requests: FakeState['requests']) =>
  requests.map(({ headers }) => headers['idempotency-key']);

export const askFor = async (page: Page, email: string) => {
  await page.goto('/recovery');
  await page.getByLabel('Email').fill(email);
  await page.getByRole('button', { name: 'Send link' }).click();
};

export const choose = async (page: Page, value = password) => {
  await page.getByLabel('New password').fill(value);
  await page.getByRole('button', { name: 'Change password' }).click();
};
