import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: 'e2e',
  fullyParallel: true,
  workers: 4,
  reporter: 'list',
  expect: { timeout: 7000 },
  use: {
    ...devices['Desktop Chrome'],
    // Audits must not catch a panel halfway through its fade.
    contextOptions: { reducedMotion: 'reduce' },
    trace: 'retain-on-failure',
  },
});
