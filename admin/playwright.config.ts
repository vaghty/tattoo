import { defineConfig } from "@playwright/test";
// Export-only interception: no frontend/backend server process is launched.
export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  timeout: 40000,
  reporter: "list",
  use: {
    baseURL: "https://admin.fixture.test",
    locale: "fa-IR",
    timezoneId: "Asia/Tehran",
    serviceWorkers: "block",
    screenshot: "only-on-failure",
    headless: true,
  },
});
