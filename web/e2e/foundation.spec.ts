import { test, expect } from "@playwright/test";

test("real Go API readiness and unknown-route contracts", async ({ request }) => {
  const ready = await request.get("/v1/ready");
  expect(ready.status()).toBe(200);
  expect(await ready.json()).toMatchObject({ status: "ready", database: "ready", schema: "ready", cache: "ready", workers: { jobs: "running" } });
  expect(ready.headers()["cache-control"]).toBe("no-store");
  const unknown = await request.get("/v1/does-not-exist");
  expect(unknown.status()).toBe(404);
  expect((await unknown.json()).code).toBe("request.not_found");
  expect(unknown.headers()["x-request-id"]).toMatch(/^req_/);
  for (const path of ["/missing-page/", "/.env", "/fonts/"]) expect((await request.get(path)).status()).toBe(404);
});

for (const width of [320, 390, 1280]) {
  test(`Persian exported page at ${width}px`, async ({ page }, testInfo) => {
    await page.setViewportSize({ width, height: 850 });
    const errors: string[] = [];
    page.on("pageerror", error => errors.push(error.message));
    await page.goto("/landing/");
    await page.waitForLoadState("networkidle");
    await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
    await expect(page.locator("#main")).toHaveCount(1);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
    expect(overflow).toBe(false);
    expect(errors).toEqual([]);
    await page.screenshot({ path: testInfo.outputPath(`landing-${width}.png`), fullPage: true });
  });
}

test.describe("production service worker", () => {
  test.use({ serviceWorkers: "allow" });
  test("production worker never caches private API data or payment documents", async ({ page, context }) => {
    await page.goto("/landing/");
    await page.evaluate(async () => { await navigator.serviceWorker.ready; });
    await page.reload();
    await page.waitForLoadState("networkidle");
    await expect.poll(() => page.evaluate(() => Boolean(navigator.serviceWorker.controller))).toBe(true);
    await page.evaluate(async () => { await fetch("/v1/ready", { cache: "no-store" }); });
    const cached = await page.evaluate(async () => {
      const names = await caches.keys();
      const entries = await Promise.all(names.map(async name => (await (await caches.open(name)).keys()).map(request => new URL(request.url).pathname)));
      return entries.flat();
    });
    expect(cached).toContain("/offline.html");
    expect(cached.some(path => path.startsWith("/v1/") || path.startsWith("/payment/") || path.startsWith("/unsubscribe/"))).toBe(false);
    await context.setOffline(true);
    await page.goto("/payment/?id=unavailable");
    await expect(page.locator("body")).toContainText("اتصال");
    await context.setOffline(false);
  });
});
