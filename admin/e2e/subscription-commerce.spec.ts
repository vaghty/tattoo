import { test, expect, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { extname, resolve } from "node:path";

const asOf = "2026-12-27T00:00:00Z";
const current = {
  revision: 1,
  paid_months: 1,
  base_price_rial: "9900000",
  name: "پرو ماهانه",
  description: "آزمایشی",
  display_priority: 10,
  recommended: false,
  starts_at: "2026-12-01T00:00:00Z",
  ends_at: null,
};
const latest = { ...current, revision: 2, base_price_rial: "10000000" };
const offer = {
  id: "pro-monthly",
  plan: "pro",
  state: "active",
  version: 2,
  current_revision: 1,
  current,
  latest,
};
const old = {
  revision: 1,
  state: "published",
  starts_at: "2026-12-27T12:00:00Z",
  ends_at: "2026-12-28T00:00:00Z",
  payable_rial: "7000000",
};
const promo = {
  id: "winter",
  offer_id: "pro-monthly",
  version: 4,
  latest: {
    revision: 3,
    offer_revision: 1,
    kind: "fixed_price",
    discount_value: "6000000",
    payable_rial: "6000000",
    base_price_rial: "9900000",
    label: "زمستان",
    starts_at: "2026-12-29T00:00:00Z",
    ends_at: "2026-12-30T00:00:00Z",
    eligibility: "all",
    total_limit: null,
    per_account_limit: null,
  },
  publications: [old],
};
const rights = [
  "offers.read",
  "offers.manage",
  "subscription.catalogue.read",
  "subscription.catalogue.manage",
  "subscription.catalogue.publish",
  "subscription.promotions.manage",
  "subscription.commerce.metrics.read",
  "subscription.sales.manage",
];
type Write = {
  key: string | undefined;
  version: string | undefined;
  body: unknown;
  path: string;
};
type Reply = { status: number; code?: string; hold?: Promise<void> };
async function fixture(
  page: Page,
  opts: {
    denied?: boolean;
    finance?: boolean;
    scheduled?: boolean;
    salesOpen?: boolean;
    badEconomics?: "price" | "stale" | "future";
    replies?: Reply[];
    receipts?: ("unknown" | "committed")[];
  } = {},
) {
  const writes: Write[] = [],
    stepUp: unknown[] = [];
  let salesOpen=!!opts.salesOpen, salesVersion=opts.salesOpen?2:1;
  let reads = 0,
    metricsReads = 0,
    actor = "adm_commerce_fixture";
  const receipts: unknown[] = [];
  const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
  await page.route("**/*", async (route) => {
    const request = route.request(),
      url = new URL(request.url()),
      path = decodeURIComponent(url.pathname);
    if (url.hostname !== "admin.fixture.test")
      return route.abort("blockedbyclient");
    const send = (json: unknown, status = 200) =>
      route.fulfill({ json, status, headers });
    if (path === "/v1/admin/session")
      return send({
        id: actor,
        name: "همکار آزمون",
        role: opts.denied ? "growth" : "super_admin",
        permissions: opts.denied ? ["offers.read"] : rights,
        expires_at: "2030-01-01T00:00:00Z",
        fresh_at: asOf,
        csrf_token: "fixture-csrf",
        purpose: "بررسی اشتراک",
      });
    if (path === "/v1/admin/subscriptions/overview") {
      reads++;
      return send({
        as_of: asOf,
        dynamic_admission: salesOpen,
        dynamic_admission_version: salesVersion,
        total: 4,
        active: 1,
        archived: 0,
        offers: [
          {
            id: "basic-free",
            plan: "basic",
            state: "inactive",
            version: 1,
            current_revision: 1,
            current: {
              ...current,
              paid_months: 0,
              base_price_rial: "0",
              name: "پایه",
            },
            latest: {
              ...current,
              paid_months: 0,
              base_price_rial: "0",
              name: "پایه",
            },
          },
          opts.scheduled ? {...offer,scheduled_revision:2,scheduled:{...latest,starts_at:"2026-12-28T00:00:00Z"},latest:{...latest,starts_at:"2026-12-28T00:00:00Z"}} : offer,
          {
            ...offer,
            id: "future",
            current: {
              ...current,
              name: "پرو آینده",
              starts_at: "2027-01-01T00:00:00Z",
            },
            latest: {
              ...latest,
              name: "پرو آینده",
              starts_at: "2027-01-01T00:00:00Z",
            },
          },
          {
            ...offer,
            id: "expired",
            current: {
              ...current,
              name: "پرو قدیمی",
              ends_at: "2026-12-26T00:00:00Z",
            },
            latest: {
              ...latest,
              name: "پرو قدیمی",
              ends_at: "2026-12-26T00:00:00Z",
            },
          },
        ],
        next_cursor: "",
      });
    }
    if (path === "/v1/admin/subscriptions/promotions")
      return send({ as_of: asOf, items: [promo], next_cursor: "" });

    if (path === "/v1/admin/subscriptions/economics-preview") {
      const body=request.postDataJSON();
      if(request.method()!=="POST"||request.headers()["x-csrf-token"]!=="fixture-csrf"||body.paid_months!==12||body.base_price_rial!=="60000000"||body.promotion_kind!=="fixed_price"||body.amount_rial!=="3000000"||body.basis_points!==0) throw Error("unexpected economics request");
      const estimate={as_of:asOf,paid_months:12,base_price_rial:"60000000",discount_rial:"57000000",sale_price_rial:"3000000",commission_basis_points:9000,monthly_included_segments:100,full_term_segments:1200,gateway_cost_rial:null,sms_per_segment_rial:"1000",sms_full_term_cost_rial:"1200000",gateway_cost_source:"unknown",sms_cost_source:"fresh_tariff_estimate",sms_cost_observed_at:asOf,unknown_costs:["gateway"],direct:{commission_rial:"0",remaining_before_unknown_costs_rial:"1800000",estimated_contribution_rial:null,margin_status:"indeterminate"},eligible_first_sale:{commission_rial:"2700000",remaining_before_unknown_costs_rial:"-900000",estimated_contribution_rial:null,margin_status:"negative"}};
      if(opts.badEconomics==="price")Object.assign(estimate,{sale_price_rial:"4000000",discount_rial:"56000000",direct:{...estimate.direct,remaining_before_unknown_costs_rial:"2800000"},eligible_first_sale:{...estimate.eligible_first_sale,commission_rial:"3600000",remaining_before_unknown_costs_rial:"-800000"}});
      if(opts.badEconomics==="stale")estimate.sms_cost_observed_at="2026-11-27T00:00:00Z";
      if(opts.badEconomics==="future")estimate.sms_cost_observed_at="2026-12-27T00:00:01Z";
      return send(estimate);
    }
    if (path === "/v1/admin/subscriptions/metrics") {
      metricsReads++;
      return send({
        as_of: asOf,
        scope: "dynamic_catalogue",
        total_offers: 4,
        active_offers: 1,
        archived_offers: 0,
        scheduled_promotions: 1,
        active_promotions: 0,
        elapsed_promotions: 0,
        terminated_promotions: 0,
        financial_evidence_status: opts.finance ? "partial_verified" : "unavailable",
        financial_evidence_reason: opts.finance ? "subscription_refund_net_evidence_not_established" : "authorized_complete_capture_projection_not_established",
        successful_sales: opts.finance ? 3 : null,
        active_subscribers: opts.finance ? 2 : null,
        gross_captured_rial: opts.finance ? "72900000" : null,
        discounts_rial: opts.finance ? "57000000" : null,
        ...(opts.finance ? {financial_as_of:asOf,breakdown_complete:true,
          by_offer:[{offer_id:"pro-annual",successful_sales:3,active_subscribers:2,gross_captured_rial:"72900000",discounts_rial:"57000000"}],
          by_revision:[{offer_id:"pro-annual",revision:"1",successful_sales:3,active_subscribers:2,gross_captured_rial:"72900000",discounts_rial:"57000000"}]
         } : {}),
        refunds_rial: null,
        net_collected_rial: null,
      });
    }
    if (path === "/v1/admin/subscriptions/promotions/winter/history")
      return send({
        as_of: asOf,
        id: "winter",
        version: 5,
        items: [
          {
            ...old,
            offer_id: "pro-monthly",
            base_price_rial: "9900000",
            label: "نسخهٔ قدیمی",
          },
        ],
        next_cursor: "",
      });
    if (path === "/v1/admin/subscriptions/offers/pro-monthly/history")
      return send({
        as_of: asOf,
        id: "pro-monthly",
        version: 2,
        items: [
          { ...latest, publication_state: "draft", current: false },
          { ...current, publication_state: "published", current: true },
        ],
        next_cursor: "",
      });
    if (
      (path.endsWith("/change")||path.endsWith("/sales/pause")) &&
      path.startsWith("/v1/admin/subscriptions/")
    ) {
      writes.push({
        key: request.headers()["idempotency-key"],
        version: request.headers()["if-match"],
        body: request.postDataJSON(),
        path,
      });
      const r = opts.replies?.[writes.length - 1];
      if (r?.hold) await r.hold;
      if (r && r.status !== 200)
        return send(
          {
            code: r.code ?? "service.unavailable",
            message: "نتیجهٔ آزمون",
            request_id: "fixture",
          },
          r.status,
        );
      if(path.endsWith("/sales/pause")){salesOpen=false;salesVersion++;return send({dynamic_admission:false,version:salesVersion});}
      return send({ id: "pro-monthly", version: 3 });
    }
    if (path === "/v1/admin/subscriptions/command-status") {
      receipts.push(request.postDataJSON());
      return send({
        as_of: asOf,
        state: opts.receipts?.[receipts.length - 1] ?? "unknown",
      });
    }
    if (path === "/v1/admin/auth/step-up") {
      stepUp.push(request.postDataJSON());
      return send({ fresh: true });
    }
    if (path === "/v1/admin/offers/configuration")
      return send({
        controls: {
          enabled: true,
          fixed_enabled: true,
          max_percentage: 100,
          default_customer_limit: 1,
        },
        templates: [],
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
      return route.fulfill({
        body: await readFile(file),
        contentType: types[extname(file)] ?? "application/octet-stream",
        headers,
      });
    } catch {
      return route.fulfill({ status: 404, body: "" });
    }
  });
  return {
    writes,
    stepUp,
    receipts,
    reads: () => reads,
    metricsReads: () => metricsReads,
    setActor: (id: string) => {
      actor = id;
    },
  };
}
async function publish(page: Page) {
  await page
    .getByRole("row", { name: /پرو ماهانه/ })
    .getByRole("button", { name: "انتشار", exact: true })
    .click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("دلیل تغییر").fill("تأیید نسخهٔ قیمت آزمایشی");
  await dialog
    .getByRole("button", { name: "تأیید و ثبت", exact: true })
    .click();
  return dialog;
}

test("permission denial prevents catalogue read", async ({ page }) => {
  const f = await fixture(page, { denied: true });
  await page.goto("/subscriptions/");
  await expect(
    page.getByRole("heading", { name: "دسترسی محدود است" }),
  ).toBeVisible();
  expect(f.reads()).toBe(0);
  await expect(
    page.getByRole("link", { name: "مدیریت اشتراک‌ها" }),
  ).toHaveCount(0);
});
test("RTL states, unavailable finance and mobile no overflow", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await fixture(page);
  await page.goto("/subscriptions/");
  await expect(page.getByRole("row", { name: /پایه/ })).toContainText(
    "پایه رایگان؛ خرید ندارد",
  );
  await expect(page.getByRole("row", { name: /پرو آینده/ })).toContainText(
    "زمان‌بندی‌شده",
  );
  await expect(page.getByRole("row", { name: /پرو قدیمی/ })).toContainText(
    "منقضی",
  );
  await expect(
    page.getByRole("heading", { name: "شاخص‌های کاتالوگ پویا" }),
  ).toBeVisible();
  await expect(
    page.getByText("هنوز قابل تأیید نیست.", { exact: false }),
  ).toBeVisible();
  await expect(page.getByRole("main")).toHaveCount(1);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth + 1,
    ),
  ).toBeTruthy();
  await page.screenshot({
    path: info.outputPath("subscriptions-320.png"),
    fullPage: true,
  });
});
test("in-flight conflict reuses exact key, version and command", async ({
  page,
}) => {
  const f = await fixture(page, {
    replies: [{ status: 409, code: "idempotency.in_flight" }],
  });
  await page.goto("/subscriptions/");
  const dialog = await publish(page);
  await expect(
    dialog.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  await expect(
    dialog.getByRole("button", { name: "بستن", exact: true }),
  ).toBeDisabled();
  await dialog.getByRole("button", { name: "بررسی همان درخواست" }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes).toHaveLength(2);
  expect(f.writes[0]).toEqual(f.writes[1]);
  expect(f.writes[0].version).toBe('"2"');
});
test("unknown then denial stays frozen; fresh-only denial retries exact body", async ({
  page,
}) => {
  const f = await fixture(page, {
    replies: [
      { status: 503 },
      { status: 403, code: "admin.fresh_auth_required" },
    ],
  });
  await page.goto("/subscriptions/");
  const dialog = await publish(page);
  await expect(
    dialog.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  await dialog.getByRole("button", { name: "بررسی همان درخواست" }).click();
  await expect(
    dialog.getByRole("button", { name: "بستن", exact: true }),
  ).toBeDisabled();
  await dialog.getByLabel("کد رمزساز تازه", { exact: false }).fill("۱۲۳۴۵۶");
  await dialog.getByRole("button", { name: "بررسی همان درخواست" }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes).toHaveLength(3);
  expect(f.writes[0]).toEqual(f.writes[1]);
  expect(f.writes[1]).toEqual(f.writes[2]);
  expect(f.stepUp).toEqual([{ code: "123456" }]);
});
test("older publication history uses fresh page version and target amount", async ({
  page,
}) => {
  const f = await fixture(page);
  await page.goto("/subscriptions/");
  await page.getByRole("button", { name: "سابقهٔ کامل" }).click();
  await page.getByRole("button", { name: /پایان دستی نسخهٔ/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("۷۰۰٬۰۰۰ تومان");
  await dialog.getByLabel("دلیل تغییر").fill("توقف نسخهٔ مشخص آزمون");
  await dialog
    .getByRole("button", { name: "تأیید و ثبت", exact: true })
    .click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes[0].body).toMatchObject({
    revision: 1,
    version: 5,
    offer_revision: 0,
    action: "terminate",
    id: "winter",
  });
  expect(f.writes[0].version).toBe('"5"');
});
test("pending command survives SPA back and return", async ({ page }) => {
  let release!: () => void;
  const hold = new Promise<void>((r) => (release = r));
  const f = await fixture(page, { replies: [{ status: 503, hold }] });
  await page.goto("/offers/");
  await page.getByRole("link", { name: "مدیریت اشتراک‌ها" }).click();
  await publish(page);
  await expect.poll(() => f.writes.length).toBe(1);
  await page.goBack();
  await expect(page).toHaveURL(/\/offers\//);
  release();
  await page.getByRole("link", { name: "مدیریت اشتراک‌ها" }).click();
  const dialog = page.getByRole("dialog");
  await expect(
    dialog.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  await expect(dialog.getByLabel("دلیل تغییر")).toHaveValue(
    "تأیید نسخهٔ قیمت آزمایشی",
  );
  await dialog.getByRole("button", { name: "بررسی همان درخواست" }).click();
  await expect(dialog).toHaveCount(0);
  expect(f.writes).toHaveLength(2);
  expect(f.writes[0]).toEqual(f.writes[1]);
});

test("successful change refreshes metrics, exact Persian draft amount", async ({
  page,
}, info) => {
  const f = await fixture(page);
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/subscriptions/");
  await expect(
    page.getByRole("heading", { name: "شاخص‌های کاتالوگ پویا" }),
  ).toBeVisible();
  await expect.poll(f.metricsReads).toBeGreaterThan(0);
  const before = f.metricsReads();
  await page.getByRole("button", { name: "پیشنهاد جدید", exact: true }).click();
  await page.getByLabel("شناسهٔ پایدار").fill("pro-three");
  await page.getByLabel("عنوان فارسی").fill("پرو سه ماهه");
  await page.getByLabel("مدت (ماه)").fill("۳");
  await page.getByLabel("قیمت کل (تومان)").fill("۲۲۰۰۰۰۰");
  await page
    .getByLabel("شروع (تاریخ میلادی، ساعت تهران)")
    .fill("2026-12-27T12:00");
  await page.getByRole("button", { name: "پیش‌نمایش و ثبت" }).click();
  const d = page.getByRole("dialog");
  await d.getByLabel("دلیل تغییر").fill("ثبت پیشنهاد سه ماهه آزمایشی");
  await d.getByRole("button", { name: "تأیید و ثبت", exact: true }).click();
  await expect(d).toHaveCount(0);
  expect(f.writes[0].body).toMatchObject({
    id: "pro-three",
    version: 0,
    action: "draft",
    draft: {
      paid_months: 3,
      price_rial: "22000000",
      starts_at: "2026-12-27T08:30:00.000Z",
    },
  });
  expect(f.writes[0].version).toBeUndefined();
  await expect.poll(f.metricsReads).toBeGreaterThan(before);
  await page.screenshot({
    path: info.outputPath("subscriptions-1280.png"),
    fullPage: true,
  });
});

test("reload recovery persists only opaque locator; unknown cannot create replacement", async ({
  page,
}) => {
  const f = await fixture(page, {
    replies: [{ status: 503 }],
    receipts: ["unknown", "committed"],
  });
  await page.goto("/subscriptions/");
  const d = await publish(page);
  await expect(
    d.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  const stored = await page.evaluate(() =>
    JSON.parse(sessionStorage.getItem("vaghty.commerce.pending.v1")!),
  );
  expect(stored).toEqual({
    actor: "adm_commerce_fixture",
    operation: "offer",
    key: f.writes[0].key,
  });
  page.on("dialog", (dialog) => dialog.accept());
  await page.reload();
  await expect(
    page.getByRole("heading", { name: "بررسی درخواست پیشین" }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "پیشنهاد جدید" })).toHaveCount(
    0,
  );
  await page.getByRole("button", { name: "بررسی وضعیت ثبت" }).click();
  await expect(
    page.getByText("هنوز ثبت موفق تأیید نشده است.", { exact: false }),
  ).toBeVisible();
  expect(f.writes).toHaveLength(1);
  await page.getByRole("button", { name: "بررسی وضعیت ثبت" }).click();
  await expect(
    page.getByRole("heading", { name: "مدیریت اشتراک‌ها" }),
  ).toBeVisible();
  expect(f.receipts).toEqual([
    { operation: "offer", key: f.writes[0].key },
    { operation: "offer", key: f.writes[0].key },
  ]);
  expect(
    await page.evaluate(() =>
      sessionStorage.getItem("vaghty.commerce.pending.v1"),
    ),
  ).toBeNull();
  expect(f.writes).toHaveLength(1);
});

test("different actor cannot recover previous opaque receipt or read reason", async ({
  page,
}) => {
  const f = await fixture(page, { replies: [{ status: 503 }] });
  await page.goto("/subscriptions/");
  const d = await publish(page);
  await expect(
    d.getByRole("button", { name: "بررسی همان درخواست" }),
  ).toBeVisible();
  f.setActor("adm_other_fixture");
  page.on("dialog", (dialog) => dialog.accept());
  await page.reload();
  await expect(
    page.getByText("درخواست پیشین متعلق به نشست دیگری است.", { exact: false }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "بررسی وضعیت ثبت" }),
  ).toHaveCount(0);
  await expect(page.getByText("تأیید نسخهٔ قیمت آزمایشی")).toHaveCount(0);
  expect(f.writes).toHaveLength(1);
  expect(f.receipts).toHaveLength(0);
});

for (const [kind, input, expected] of [
  [
    "fixed_price",
    "۳۰۰۰۰۰",
    { kind: "fixed_price", amount_rial: "3000000", basis_points: 0 },
  ],
  [
    "fixed_amount",
    "۲۰۰۰۰۰",
    { kind: "fixed_amount", amount_rial: "2000000", basis_points: 0 },
  ],
  [
    "percentage_bps",
    "۴۹۰۰",
    { kind: "percentage_bps", amount_rial: "0", basis_points: 4900 },
  ],
] as const) {
  test(`promotion editor sends exact ${kind} terms and bounded eligibility`, async ({
    page,
  }) => {
    const f = await fixture(page);
    await page.goto("/subscriptions/");
    await page.getByRole("button", { name: "تخفیف جدید", exact: true }).click();
    await page.getByLabel("شناسهٔ پایدار").fill("promo-editor");
    await page.getByLabel("شناسهٔ پیشنهاد فعال").fill("pro-monthly");
    await page.getByLabel("شمارهٔ نسخهٔ منتشرشدهٔ پیشنهاد").fill("۱");
    await page.getByLabel("عنوان فارسی").fill("تخفیف آزمایشی");
    await page.getByLabel("نوع تخفیف").selectOption(kind);
    await page.locator('input[name="amount"]').fill(input);
    await page.getByLabel("مخاطبان").selectOption("new");
    await page.getByLabel("سقف کل (صفر = نامحدود)").fill("۱۰");
    await page.getByLabel("سقف هر حساب (صفر = نامحدود)").fill("۱");
    await page
      .getByLabel("شروع (تاریخ میلادی، ساعت تهران)")
      .fill("2026-12-27T12:00");
    await page
      .getByLabel("پایان (تاریخ میلادی، ساعت تهران)")
      .fill("2026-12-28T12:00");
    await page.getByRole("button", { name: "پیش‌نمایش و ثبت" }).click();
    const d = page.getByRole("dialog");
    await d.getByLabel("دلیل تغییر").fill("ثبت تخفیف آزمایشی محدود");
    await d.getByRole("button", { name: "تأیید و ثبت", exact: true }).click();
    await expect(d).toHaveCount(0);
    expect(f.writes).toHaveLength(1);
    expect(f.writes[0].body).toMatchObject({
      id: "promo-editor",
      offer_id: "pro-monthly",
      offer_revision: 1,
      version: 0,
      action: "draft",
      draft: {
        ...expected,
        audience: "new",
        total_limit: 10,
        account_limit: 1,
        starts_at: "2026-12-27T08:30:00.000Z",
        ends_at: "2026-12-28T08:30:00.000Z",
      },
    });
  });
}

test("verified dynamic financial totals and immutable offer breakdown do not invent refunds",async({page})=>{
 await page.setViewportSize({width:320,height:900});
 await fixture(page,{finance:true});
 await page.goto("/subscriptions/");
 await expect(page.getByRole("heading",{name:"شواهد مالی تأییدشدهٔ کاتالوگ پویا"})).toBeVisible();
 await expect(page.getByText("۷٬۲۹۰٬۰۰۰ تومان",{exact:true})).toBeVisible();
 await expect(page.getByText("۵٬۷۰۰٬۰۰۰ تومان",{exact:true})).toBeVisible();
 await expect(page.getByText("بازپرداخت و درآمد خالص هنوز قابل تأیید نیست.",{exact:false})).toBeVisible();
 await expect(page.getByText("pro-annual",{exact:true}).last()).toBeVisible();
 await page.getByText("تفکیک نسخهٔ تاریخی پیشنهاد",{exact:true}).click();
 await expect(page.getByText("pro-annual / 1",{exact:true})).toBeVisible();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
});

test("scheduled price preserves current price and supports explicit cancellation",async({page})=>{
 const f=await fixture(page,{scheduled:true});
 await page.goto("/subscriptions/");
 const row=page.getByRole("row",{name:/پرو ماهانه/}).first();
 await expect(row.getByRole("cell",{name:/۹۹۰٬۰۰۰ تومان/})).toContainText("۹۹۰٬۰۰۰ تومان");
 await expect(row.getByText("جایگزین زمان‌بندی‌شده:",{exact:false})).toBeVisible();
 await expect(row.getByRole("button",{name:"انتشار",exact:true})).toHaveCount(0);
 await row.getByRole("button",{name:"لغو زمان‌بندی"}).click();
 await expect(page.getByRole("dialog")).toContainText("لغو جایگزینی زمان‌بندی‌شده");
 await page.getByLabel("دلیل تغییر").fill("لغو زمان‌بندی برای بررسی");
 await page.getByRole("button",{name:"تأیید و ثبت"}).click();
 await expect.poll(()=>f.writes.length).toBe(1);
 expect(f.writes[0].version).toBe('"2"');
 expect(f.writes[0].body).toMatchObject({action:"cancel_schedule",version:2,revision:0,confirmed:true});
});

test("unit economics preview shows conditional loss and unknown fee without mutation",async({page})=>{
 const f=await fixture(page);await page.setViewportSize({width:320,height:780});await page.goto("/subscriptions/");
 const panel=page.getByRole("region",{name:"پیش‌نمایش هزینه و حاشیهٔ مشارکت"});
 await panel.getByLabel("روش محاسبهٔ تخفیف فرضی").selectOption("fixed_price");
 await panel.getByLabel("مبلغ فرضی (تومان)").fill("۳۰۰۰۰۰");
 await panel.getByRole("button",{name:"محاسبهٔ فرضی"}).click();
 await expect(panel.getByText("هشدار: این سناریو با هزینه‌های معلوم نیز زیان‌ده است.")).toBeVisible();
 await expect(panel.getByText("۲۷۰٬۰۰۰ تومان",{exact:true})).toBeVisible();
 await expect(panel.getByText("−۹۰٬۰۰۰ تومان",{exact:true})).toBeVisible();
 await expect(panel.getByText("نامشخص",{exact:true})).toHaveCount(3);
 expect(f.writes).toHaveLength(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
 await panel.getByLabel("مبلغ فرضی (تومان)").fill("۴۰۰۰۰۰");
 await expect(panel.getByText("هشدار: این سناریو با هزینه‌های معلوم نیز زیان‌ده است.")).toHaveCount(0);
});

for(const badEconomics of ["price","stale","future"] as const)test("rejects malformed hypothetical estimate "+badEconomics,async({page})=>{
 const f=await fixture(page,{badEconomics});await page.goto("/subscriptions/");
 const panel=page.getByRole("region",{name:"پیش‌نمایش هزینه و حاشیهٔ مشارکت"});
 await panel.getByLabel("روش محاسبهٔ تخفیف فرضی").selectOption("fixed_price");
 await panel.getByLabel("مبلغ فرضی (تومان)").fill("۳۰۰۰۰۰");
 await panel.getByRole("button",{name:"محاسبهٔ فرضی"}).click();
 await expect(panel.getByText("نتیجهٔ محاسبه قابل تأیید نیست.")).toBeVisible();
 await expect(panel.getByText("قیمت فروش پیشنهادی",{exact:true})).toHaveCount(0);
 expect(f.writes).toHaveLength(0);
});

test("authorized dynamic stop requires explicit version and confirmation, no enable control",async({page})=>{
 const f=await fixture(page,{salesOpen:true});await page.goto("/subscriptions/");
 await page.getByRole("button",{name:"توقف پذیرش فروش پویا"}).click();
 const dialog=page.getByRole("dialog");
 await expect(dialog.getByText("فقط پذیرش سفارش جدید کاتالوگ پویا متوقف می‌شود.",{exact:false})).toBeVisible();
 await dialog.getByLabel("دلیل").fill("توقف آزمایشی پذیرش");
 await dialog.getByRole("button",{name:"تأیید و ثبت"}).click();
 await expect.poll(()=>f.writes.length).toBe(1);
 expect(f.writes[0].path).toBe("/v1/admin/subscriptions/sales/pause");
 expect(f.writes[0].version).toBe('"2"');
 expect(f.writes[0].body).toMatchObject({action:"pause",version:2,confirmed:true,reason:"توقف آزمایشی پذیرش"});
 await expect(page.getByRole("button",{name:"توقف پذیرش فروش پویا"})).toHaveCount(0);
});

test("unknown dynamic stop preserves opaque sales receipt and never creates replacement",async({page})=>{
 const f=await fixture(page,{salesOpen:true,replies:[{status:503}],receipts:["unknown","committed"]});
 await page.goto("/subscriptions/");
 await page.getByRole("button",{name:"توقف پذیرش فروش پویا"}).click();
 const d=page.getByRole("dialog");await d.getByLabel("دلیل تغییر").fill("توقف آزمایشی پذیرش");
 await d.getByRole("button",{name:"تأیید و ثبت"}).click();
 await expect(d.getByRole("button",{name:"بررسی همان درخواست"})).toBeVisible();
 const stored=await page.evaluate(()=>JSON.parse(sessionStorage.getItem("vaghty.commerce.pending.v1")!));
 expect(stored).toEqual({actor:"adm_commerce_fixture",operation:"sales",key:f.writes[0].key});
 page.on("dialog",dialog=>dialog.accept());await page.reload();
 await expect(page.getByRole("heading",{name:"بررسی درخواست پیشین"})).toBeVisible();
 await expect(page.getByRole("button",{name:"توقف پذیرش فروش پویا"})).toHaveCount(0);
 await page.getByRole("button",{name:"بررسی وضعیت ثبت"}).click();
 await expect(page.getByText("هنوز ثبت موفق تأیید نشده است.",{exact:false})).toBeVisible();
 expect(f.receipts[0]).toEqual({operation:"sales",key:stored.key});
 expect(f.writes).toHaveLength(1);
 await page.getByRole("button",{name:"بررسی وضعیت ثبت"}).click();
 await expect(page.getByRole("heading",{name:"مدیریت اشتراک‌ها"})).toBeVisible();
 expect(f.writes).toHaveLength(1);
});
