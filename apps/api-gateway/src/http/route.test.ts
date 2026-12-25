import type { Request } from 'express';
import { expect, it } from 'vitest';
import { contractRoute } from './route.ts';

it.each([
  [{ openapi: { openApiRoute: '/users/{me}' }, route: { path: '/users/:me' } }, '/users/{me}'],
  // Rate-limited before the validator: the same series as every other answer of the route.
  [{ route: { path: '/auth/recovery/:rescue_token' } }, '/auth/recovery/{rescue_token}'],
  [{}, 'unmatched'],
])('names the route of %j', (request, route) => {
  expect(contractRoute(request as unknown as Request)).toBe(route);
});
