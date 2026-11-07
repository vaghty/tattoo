import { test, expect, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { extname, resolve } from "node:path";

async function fixture(
  page: Page,
  options: { finance?: boolean; unknown?: boolean } = {},
) {
  const writes: { key: string | undefined; body: unknown }[] = [];
  let configurationReads = 0;
  const configuration = {
    controls: {
      enabled: true,
      fixed_enabled: true,
      max_percentage: 100,
      default_customer_limit: 1,
    },
    templates: [
      {
        id: "first_visit",
        title: "اولین نوبت با تخفیف",
        description: "پیشنهاد برای اولین مراجعه",
        enabled: true,
      },
      {
        id: "referral",
        title: "معرفی دوستان",
        description: "به تأیید معرفی نیاز دارد",
        enabled: false,
      },
    ],
  };
  const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
  await page.route("**/*", async (route) => {
    const request = route.request();
    const path = decodeURIComponent(new URL(request.url()).pathname);
    const send = (json: unknown, status = 200) =>
      route.fulfill({ json, status, headers });
    if (path === "/v1/admin/session")
      return send({
        id: "adm_offers_fixture",
        name: "همکار آزمون",
        role: options.finance ? "finance" : "growth",
        permissions: options.finance
          ? ["finance.read"]
          : ["offers.read", "offers.manage"],
        expires_at: "2030-01-01T00:00:00Z",
        fresh_at: new Date().toISOString(),
        csrf_token: "fixture-csrf",
        purpose: "بررسی کمپین‌های آزمون",
      });
    if (path === "/v1/admin/offers/configuration") {
      configurationReads++;
      return send(configuration);
    }
    if (path === "/v1/admin/offers/controls") {
      writes.push({
        key: request.headers()["idempotency-key"],
        body: request.postDataJSON(),
      });
      if (options.unknown && writes.length === 1) return route.abort("failed");
      return send({ updated: true });
    }
    if (path === "/v1/admin/offers/off_private_fixture")
      return send({
        id: "off_private_fixture",
        name: "پیشنهاد خصوصی",
        business_id: "biz_offers_fixture",
        status: "active",
        category: "personal",
        template_id: "personal",
        version: 1,
        discount: { type: "percentage", value: "30" },
        schedule: { starts_at: null, expires_at: null },
        rule_types: [],
        performance: {
          assignments: 1,
          bookings: 1,
          completed: 0,
          discount_rial: "0",
        },
        events: [
          {
            kind: "offer.saved",
            resource_id: "off_private_fixture",
            created_at: new Date().toISOString(),
          },
        ],
      });
    if (path.startsWith("/v1/admin/")) return send({});
    const root = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? "out");
    const file = resolve(
      root,
      "." + path + (path.endsWith("/") ? "index.html" : ""),
    );
    if (!file.startsWith(root + "/")) return route.abort();
    const types: Record<string, string> = {
      ".html": "text/html",
      ".js": "text/javascript",
      ".css": "text/css",
      ".txt": "text/plain",
      ".svg": "image/svg+xml",
      ".woff2": "font/woff2",
    };
    try {
      await route.fulfill({
        body: await readFile(file),
        contentType: types[extname(file)] ?? "application/octet-stream",
        headers,
      });
    } catch {
      await route.fulfill({ status: 404, body: "" });
    }
  });
  return { writes, reads: () => configurationReads };
}

test("growth controls preserve the exact command after an unknown result", async ({
  page,
}) => {
  const f = await fixture(page, { unknown: true });
  await page.goto("/offers/");
  await page.getByLabel("حداکثر درصد مجاز").fill("75");
  await page.getByRole("button", { name: "بررسی و ثبت تنظیمات" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("دلیل تغییر").fill("تنظیم سقف مجاز کمپین‌های آزمون");
  await dialog.getByRole("button", { name: "تأیید و ثبت تغییر" }).click();
  await expect(
    dialog.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  await expect(dialog.getByLabel("دلیل تغییر")).toBeDisabled();
  await expect(
    dialog.getByRole("button", { name: "بستن", exact: true }),
  ).toBeDisabled();
  await dialog.getByRole("button", { name: "بررسی همان درخواست" }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes).toHaveLength(2);
  expect(f.writes[0]).toEqual(f.writes[1]);
  expect(f.writes[0].key).toBeTruthy();
  expect(f.writes[0].body).toMatchObject({
    action: "configure",
    controls: { max_percentage: 75 },
  });
});

test("finance staff cannot open offer controls or fetch their configuration", async ({
  page,
}) => {
  const f = await fixture(page, { finance: true });
  await page.goto("/offers/");
  await expect(
    page.getByRole("heading", { name: "دسترسی محدود است" }),
  ).toBeVisible();
  expect(f.reads()).toBe(0);
  await expect(
    page.getByRole("link", { name: "پیشنهادها و تخفیف‌ها" }),
  ).toHaveCount(0);
});

test("private campaign inspection and safety pause work in Persian at320pixels", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  const f = await fixture(page);
  await page.goto("/offers/");
  await page.getByLabel("شناسهٔ پیشنهاد").fill("off_private_fixture");
  await page.getByRole("button", { name: "بررسی کمپین", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "پیشنهاد خصوصی" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "توقف این کمپین" }).click();
  const dialog = page.getByRole("dialog");
  await dialog
    .getByLabel("دلیل تغییر")
    .fill("توقف کمپین برای بررسی شرایط تخفیف");
  await dialog.getByRole("button", { name: "تأیید و ثبت تغییر" }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes[0].body).toMatchObject({
    action: "disable",
    offer_id: "off_private_fixture",
  });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth + 1,
    ),
  ).toBeTruthy();
  await page.screenshot({
    path: info.outputPath("offer-controls-320.png"),
    fullPage: true,
  });
});
