// Helpers for the signup flow and its status page.
import type { Page } from '@playwright/test';
import type { FakeState } from './fake-state.ts';

export const statusPage = /\/signup\/[0-9a-f-]{36}$/;
export const email = 'grace@example.com';

export const signups = (gateway: FakeState) =>
  gateway.requests.filter(({ path }) => path === '/auth/signup');

export const statusChecks = (gateway: FakeState) =>
  gateway.requests.filter(({ path }) => /^\/users\/[0-9a-f-]{36}$/.test(path));

export const register = async (page: Page) => {
  await page.goto('/signup');
  await page.getByLabel('Name').fill('Grace Hopper');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password').fill('a-long-password');
  await page.getByRole('button', { name: 'Create account' }).click();
};

/** A registration that already exists in the gateway, for pages opened directly. */
export const registered = (gateway: FakeState, status: 'pending' | 'active' | 'rejected') => {
  const id = '5d0c2b1e-7a43-4f0a-8c1d-3e9b6a2f4c55';
  gateway.users.set(email, { id, name: 'Grace', email, password: 'a-long-password', status });
  return `/signup/${id}`;
};
