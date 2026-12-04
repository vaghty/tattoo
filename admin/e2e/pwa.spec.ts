import { test, expect } from "@playwright/test";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { resolve, extname } from "node:path";
test.use({ serviceWorkers: "allow" });
test("admin PWA installs its public shell and keeps private responses out of offline storage", async ({
  page,
}) => {
  const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
  let originUnavailable = false;
  const server = createServer(async (req, res) => {
    // Drop connections at the origin instead of asking the browser automation
    // backend to intercept all traffic. The active service worker still owns
    // the navigation in Chromium, Firefox and WebKit.
    if (originUnavailable) {
      res.destroy();
      return;
    }
    if (req.url?.startsWith("/v1/")) {
      res.writeHead(401, {
        "Content-Type": "application/json",
        "Cache-Control": "no-store",
      });
      res.end(
        JSON.stringify({
          message: "ورود لازم است",
          private_marker: "private-test-only",
        }),
      );
      return;
    }
    const path = new URL(req.url || "/", "http://localhost").pathname;
    const file = resolve(
      "out",
      "." + path + (path.endsWith("/") ? "index.html" : ""),
    );
    if (!file.startsWith(resolve("out") + "/")) {
      res.writeHead(404);
      res.end();
      return;
    }
    try {
      const body = await readFile(file);
      res.writeHead(200, {
        ...headers,
        "Content-Type":
          (
            {
              ".html": "text/html; charset=utf-8",
              ".js": "application/javascript",
              ".css": "text/css",
              ".svg": "image/svg+xml",
              ".png": "image/png",
              ".webmanifest": "application/manifest+json",
              ".woff2": "font/woff2",
              ".txt": "text/plain",
            } as Record<string, string>
          )[extname(file)] || "application/octet-stream",
        "Cache-Control": "no-store",
      });
      res.end(body);
    } catch {
      res.writeHead(404);
      res.end();
    }
  });
  await new Promise<void>((r) => server.listen(0, "127.0.0.1", r));
  const address = server.address();
  if (!address || typeof address === "string")
    throw new Error("test server failed");
  const origin = `http://127.0.0.1:${address.port}`;
  try {
    await page.goto(origin);
    await expect(page.getByLabel("نام کاربری", { exact: true })).toBeVisible();
    await expect(page.locator('link[rel="icon"]')).toHaveAttribute(
      "href",
      "/logo.svg",
    );
    const manifest = await page.evaluate(async () => {
      const url = document.querySelector<HTMLLinkElement>(
        'link[rel="manifest"]',
      )!.href;
      return (await fetch(url)).json();
    });
    expect(manifest.display).toBe("standalone");
    expect(manifest.name).toBe("مدیریت وقتی");
    expect(manifest.icons.map((x: { sizes: string }) => x.sizes)).toEqual([
      "192x192",
      "512x512",
      "512x512",
      "any",
    ]);
    expect(manifest.icons.find((icon: { purpose?: string }) => icon.purpose === "maskable").src).toBe("/icon-maskable-512.png");
    await expect(page.locator('link[rel="apple-touch-icon"]')).toHaveAttribute("href", "/apple-touch-icon.png");
    await page.evaluate(() => navigator.serviceWorker.ready);
    await expect
      .poll(() =>
        page.evaluate(() => Boolean(navigator.serviceWorker.controller)),
      )
      .toBe(true);
    await page.evaluate(() =>
      fetch("/v1/admin/private-test").then((r) => r.json()),
    );
    const cached = await page.evaluate(async () => {
      const names = await caches.keys();
      const urls: string[] = [];
      for (const name of names) {
        const cache = await caches.open(name);
        for (const request of await cache.keys())
          urls.push(new URL(request.url).pathname);
      }
      return urls.sort();
    });
    expect(cached).toEqual([
      "/icon-192.png",
      "/icon-512.png",
      "/logo.svg",
      "/offline.html",
    ]);
    await expect(
      page.getByRole("button", { name: "نصب مدیریت وقتی", exact: true }),
    ).toBeVisible();
    await page.evaluate(() => {
      const link = document.createElement("a");
      link.href = "/manage/";
      link.textContent = "باز کردن مدیریت";
      document.body.append(link);
    });
    originUnavailable = true;
    await page.getByRole("link", { name: "باز کردن مدیریت", exact: true }).click();
    await expect(
      page.getByRole("heading", { name: "برای ادامه به اینترنت وصل شوید" }),
    ).toBeVisible();
    await expect(page.getByText("private-test-only")).toHaveCount(0);
    originUnavailable = false;
    await page.getByRole("link", { name: "بررسی دوبارهٔ اتصال" }).click();
    await expect(page.getByLabel("نام کاربری", { exact: true })).toBeVisible();
  } finally {
    originUnavailable = false;
    server.closeAllConnections();
    await new Promise<void>((r, e) =>
      server.close((err) => (err ? e(err) : r())),
    );
  }
});
