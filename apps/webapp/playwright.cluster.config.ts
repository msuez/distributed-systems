import { defineConfig, devices } from '@playwright/test';

/** Against the system deployed in the local cluster: `make test-e2e-cluster`. */
export default defineConfig({
  testDir: 'e2e-cluster',
  reporter: 'list',
  timeout: 60_000,
  expect: { timeout: 20_000 },
  use: { baseURL: 'http://app.localhost:8090', trace: 'retain-on-failure' },
  projects: [
    { name: 'desktop', use: devices['Desktop Chrome'] },
    { name: 'phone', use: devices['Pixel 7'] },
  ],
});
