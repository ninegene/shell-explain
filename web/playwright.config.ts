import { defineConfig, devices } from '@playwright/test';
// `npm test` picks a free port; the default avoids the dev/preview port (4410).
const port = process.env.WEB_TEST_PORT ?? '4412';
const origin = `http://127.0.0.1:${port}`;
export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  // One worker per CPU core on CI; keep 2 on a laptop.
  workers: process.env.CI ? '100%' : 2,
  reporter: 'list',
  use: { baseURL: origin, trace: 'retain-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: `npm run build && npm run preview -- --port ${port} --ignore-lock`,
    url: origin,
    timeout: 120000,
    reuseExistingServer: false,
  },
});
