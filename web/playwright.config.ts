import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  timeout: 90_000,
  workers: 1,
  retries: 0,
  reporter: "list",
  use: { baseURL: "http://127.0.0.1:18080", locale: "fa-IR", timezoneId: "Asia/Tehran", trace: "retain-on-failure", screenshot: "only-on-failure" },
  webServer: { command: "bash ../scripts/test-server.sh", url: "http://127.0.0.1:18080/v1/ready", reuseExistingServer: false, timeout: 120_000 },
});
