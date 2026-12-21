import { randomUUID } from 'node:crypto';
import { defineConfig, devices } from '@playwright/test';

// The sample users of the throwaway database get a new password on every run. It is
// kept in the environment, so the servers and the test see the same one.
process.env['SEED_PASSWORD'] = process.env['E2E_PASSWORD'] ??= `E2e-${randomUUID()}`;

/**
 * End-to-end test: it starts the real API (on an empty copy of the test database) and
 * the real Angular app, then uses them in a browser like a person would.
 */
export default defineConfig({
  testDir: './e2e',
  timeout: 90_000,
  workers: 1, // the steps share one database
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: 'http://localhost:4300',
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
  },
  // Locally the Edge of Windows is used, so nothing is downloaded. CI installs Chromium.
  projects: [
    {
      name: 'browser',
      use: { ...devices['Desktop Chrome'], channel: process.env['CI'] ? undefined : 'msedge' },
    },
  ],
  webServer: [
    {
      command: 'go run ./cmd/e2e',
      cwd: '../backend',
      url: 'http://127.0.0.1:8090/api/v1/health/ready',
      timeout: 180_000,
      reuseExistingServer: false,
    },
    {
      command: 'npx ng serve --port 4300 --proxy-config e2e/proxy.conf.json',
      url: 'http://localhost:4300',
      timeout: 180_000,
      reuseExistingServer: false,
    },
  ],
});
