import { defineConfig } from "@playwright/test";

// StrictMode effect replay is intentionally checked against a development build.
export default defineConfig({
  testDir: "./e2e",
  testMatch: "refinement.spec.ts",
  workers: 1,
  timeout: 90000,
  use: {
    baseURL: "http://127.0.0.1:18088",
    locale: "fa-IR",
    serviceWorkers: "block",
  },
  webServer: {
    command: "yarn next dev --webpack --hostname 127.0.0.1 -p 18088",
    url: "http://127.0.0.1:18088/business/",
    reuseExistingServer: false,
    timeout: 120000,
  },
});
