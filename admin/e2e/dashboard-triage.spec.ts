import { expect, test, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { extname, resolve } from "node:path";

// Use the exported admin entry point and synthetic API responses. No server,
// database, vendor, real session or personal data is involved.
const ORIGIN = "https://admin.fixture.test";
const STAFF = "adm_dashboard_fixture";
const NOW = new Date("2026-12-05T07:00:00Z");
const CURRENT = "2026-12-05T06:59:30Z";
const PREVIOUS = "2026-12-04T20:45:00Z";

const market = {
  as_of: CURRENT,
  registered_businesses: 120,
  published_businesses: 88,
  bookings_today: 11,
  completed_today: 0,
  cancelled_today: 0,
};
const support = [
  "overview.read",
  "businesses.read",
  "bookings.read",
  "cases.read",
  "notifications.read",
  "policies.read",
];
const rows = [
  {
    id: "case_fixture_highest",
    title: "پروندهٔ فوری آزمون",
    priority: "urgent",
    status: "escalated",
    owner_id: null,
    owner_name: null,
    due_at: "2026-12-05T03:40:00Z",
  },
  {
    id: "case_fixture_mine_urgent",
    title: "ارجاع فوری به مسئول آزمون",
    priority: "urgent",
    status: "open",
    owner_id: STAFF,
    owner_name: "همکار آزمون",
    due_at: null,
  },
  {
    id: "case_fixture_mine",
    title: "پروندهٔ پیگیری من",
    priority: "high",
    status: "investigating",
    owner_id: STAFF,
    owner_name: "همکار آزمون",
    due_at: "2026-12-05T08:30:00Z",
  },
  ...Array.from({ length: 4 }, (_, n) => ({
    id: `case_fixture_${n}`,
    title:
      n === 0 ? `شناسهٔ طولانی ${"fixture".repeat(26)}` : `پروندهٔ عادی ${n}`,
    priority: "normal",
    status: n === 1 ? "paused" : "open",
    owner_id: "adm_other_fixture",
    owner_name: "مسئول آزمون",
    due_at: null,
  })),
];
type Reply = { json: unknown; status?: number };
type Overrides = {
  permissions?: string[];
  role?: string;
  cases?: (url: URL, normal: Reply) => Reply | Promise<Reply>;
  overview?: Reply;
  asOf?: string;
};
type Seen = { endpoint: string; method: string; query: Record<string, string> };

async function fixture(page: Page, options: Overrides = {}) {
  const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
  const out = resolve("out");
  const reads: Seen[] = [];
  const unexpected: Seen[] = [];
  await page.clock.setFixedTime(NOW);
  await page.route("**/*", async (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== ORIGIN) return route.abort();
    const path = url.pathname;
    if (path.startsWith("/v1/admin/")) {
      const endpoint = path.slice("/v1/admin".length);
      const event = {
        endpoint,
        method: route.request().method(),
        query: Object.fromEntries(url.searchParams),
      };
      if (endpoint === "/auth/activity" && event.method === "POST") {
        // Existing shell heartbeat on trusted input, not a dashboard mutation.
        return route.fulfill({ status: 204 });
      }
      reads.push(event);
      const send = async ({ json, status = 200 }: Reply) => {
        if (route.request().failure()) return;
        try {
          await route.fulfill({
            status,
            json,
            headers: { "cache-control": "no-store" },
          });
        } catch (error) {
          if (!route.request().failure()) throw error;
          // The view intentionally aborts requests after a filter change.
        }
      };
      if (event.method !== "GET") {
        unexpected.push(event);
        return send({
          status: 405,
          json: { message: "Unexpected fixture write." },
        });
      }
      if (endpoint === "/session") {
        return send({
          json: {
            role: options.role ?? "support",
            id: STAFF,
            name: "همکار آزمون",
            purpose: "بررسی خواندنی مجموعهٔ آزمون",
            permissions: options.permissions ?? support,
            csrf_token: "fixture-csrf",
            fresh_at: CURRENT,
            expires_at: "2027-01-01T10:00:00Z",
          },
        });
      }
      if (endpoint === "/overview")
        return send(options.overview ?? { json: market });
      if (endpoint === "/cases") {
        const { priority, owner, limit } = event.query;
        const matching = rows.filter(
          (row) =>
            (!priority || row.priority === priority) &&
            (!owner ||
              (owner === "unassigned"
                ? !row.owner_id
                : row.owner_id === owner)),
        );
        const normal = {
          json: {
            items: matching.slice(0, Number(limit)),
            total: matching.length,
            next_cursor:
              matching.length > Number(limit) ? "fixture_cursor" : "",
            as_of: options.asOf ?? CURRENT,
          },
        };
        return send(options.cases ? await options.cases(url, normal) : normal);
      }
      if (endpoint === "/cases/" + rows[0].id) {
        return send({
          json: {
            ...rows[0],
            category: "booking",
            updated_at: CURRENT,
            created_at: CURRENT,
            events: [],
          },
        });
      }
      if (
        ["/bookings", "/notifications", "/transactions", "/outgoing"].includes(
          endpoint,
        )
      ) {
        return send({
          json: { items: [], total: 0, next_cursor: "", as_of: CURRENT },
        });
      }
      unexpected.push(event);
      return send({
        status: 404,
        json: { message: "Unexpected fixture route." },
      });
    }
    const filename = resolve(
      out,
      "." + decodeURIComponent(path) + (path.endsWith("/") ? "index.html" : ""),
    );
    if (!filename.startsWith(out + "/")) return route.abort();
    const types: Record<string, string> = {
      ".html": "text/html",
      ".js": "text/javascript",
      ".css": "text/css",
      ".json": "application/json",
      ".txt": "text/plain",
      ".woff2": "font/woff2",
      ".svg": "image/svg+xml",
    };
    try {
      return route.fulfill({
        body: await readFile(filename),
        contentType: types[extname(filename)] || "application/octet-stream",
        headers,
      });
    } catch {
      return route.fulfill({
        status: 404,
        body: "Fixture export file missing.",
      });
    }
  });
  return { reads, unexpected };
}

const queue = (page: Page) =>
  page.getByRole("region", { name: "صف پیگیری پرونده‌ها" });
const metrics = (page: Page) =>
  page.getByRole("region", { name: "وضعیت ثبت‌شدهٔ بازار" });
const followUp = (page: Page) =>
  page.getByRole("region", { name: "مسیرهای پیگیری" });

test("case triage reports scoped total, renders a bounded list and opens the actual case", async ({
  page,
}) => {
  const { reads, unexpected } = await fixture(page);
  await page.goto("/");
  const inbox = queue(page);
  await expect(inbox.getByRole("status")).toHaveText(
    "نمایش ۵ از ۷ پرونده در این فیلتر",
  );
  await expect(inbox.getByRole("listitem")).toHaveCount(5);
  await expect(inbox.getByRole("listitem").first()).toContainText(
    "موعد گذشته در زمان گزارش:",
  );
  await expect(inbox.getByRole("listitem").first()).toContainText("بدون مسئول");
  await expect(inbox.getByRole("listitem").nth(1)).toContainText("مسئول: شما");
  await expect(
    inbox.getByRole("link", { name: "باز کردن کارتابل کامل" }),
  ).toHaveAttribute("href", "/inbox/");
  expect(reads.filter((event) => event.endpoint === "/cases")).toEqual([
    {
      endpoint: "/cases",
      method: "GET",
      query: { status: "active", limit: "5" },
    },
  ]);
  await inbox.getByRole("link", { name: rows[0].title, exact: true }).click();
  await expect(page).toHaveURL(/\/cases\/show\/\?id=case_fixture_highest$/);
  await expect(
    page.getByRole("heading", { name: rows[0].title, exact: true }),
  ).toBeVisible();
  expect(unexpected).toEqual([]);
});

test("native keyboard filters request server-owned urgent, personal and unassigned queues", async ({
  page,
}) => {
  const { reads } = await fixture(page);
  await page.goto("/");
  const inbox = queue(page);
  await expect(inbox.getByRole("status")).toContainText("نمایش ۵ از ۷");
  await inbox.getByRole("button", { name: "تازه‌سازی پرونده‌ها" }).focus();
  await page.keyboard.press("Tab");
  await expect(inbox.getByRole("radio", { name: "همهٔ فعال" })).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(
    inbox.getByRole("radio", { name: "فوری", exact: true }),
  ).toBeChecked();
  await expect(inbox.getByRole("status")).toContainText("نمایش ۲ از ۲");
  await page.keyboard.press("ArrowDown");
  await expect(
    inbox.getByRole("radio", { name: "پرونده‌های من" }),
  ).toBeChecked();
  await expect(
    inbox.getByRole("link", { name: "پروندهٔ پیگیری من" }),
  ).toBeVisible();
  await expect(inbox.getByRole("link", { name: rows[0].title })).toHaveCount(0);
  await page.keyboard.press("ArrowDown");
  await expect(
    inbox.getByRole("radio", { name: "بدون مسئول", exact: true }),
  ).toBeChecked();
  await expect(inbox.getByRole("status")).toContainText("نمایش ۱ از ۱");
  expect(
    reads
      .filter(({ endpoint }) => endpoint === "/cases")
      .map(({ query }) => query),
  ).toEqual([
    { limit: "5", status: "active" },
    { limit: "5", status: "active", priority: "urgent" },
    { limit: "5", status: "active", owner: STAFF },
    { limit: "5", status: "active", owner: "unassigned" },
  ]);
});

test("late results from a prior queue never replace the selected scope", async ({
  page,
}) => {
  let finishUrgent!: () => void;
  await fixture(page, {
    cases: async (url, normal) => {
      if (url.searchParams.get("priority") === "urgent") {
        await new Promise<void>((complete) => {
          finishUrgent = complete;
        });
      }
      return normal;
    },
  });
  await page.goto("/");
  const inbox = queue(page);
  await expect(inbox.getByRole("link", { name: rows[0].title })).toBeVisible();
  await inbox.getByText("فوری", { exact: true }).first().click();
  await expect.poll(() => !!finishUrgent).toBe(true);
  await expect(inbox.getByRole("status")).toHaveText(
    "در حال دریافت پرونده‌ها…",
  );
  await expect(inbox.getByRole("listitem")).toHaveCount(0);
  try {
    await inbox.getByText("پرونده‌های من", { exact: true }).click();
    await expect(
      inbox.getByRole("link", { name: "پروندهٔ پیگیری من" }),
    ).toBeVisible();
  } finally {
    finishUrgent();
  }
  await expect(inbox.getByRole("link", { name: rows[0].title })).toHaveCount(0);
});

test("outage, confirmed empty and access denial remain distinct across focused retry", async ({
  page,
}) => {
  let state = 503;
  const { reads } = await fixture(page, {
    cases: () =>
      state === 200
        ? { json: { items: [], total: 0, next_cursor: "", as_of: CURRENT } }
        : { status: state, json: { request_id: "req_dashboard_fixture" } },
  });
  await page.goto("/");
  const inbox = queue(page);
  const refresh = inbox.getByRole("button", { name: "تازه‌سازی پرونده‌ها" });
  await expect(inbox.getByRole("alert")).toContainText(
    "دادهٔ پرونده‌ها در دسترس نیست.",
  );
  await expect(inbox.getByRole("alert")).toContainText("req_dashboard_fixture");
  await expect(
    inbox.getByText("در گزارش این فیلتر پروندهٔ فعالی نیست."),
  ).toHaveCount(0);
  await expect(metrics(page).getByText("۱۲۰", { exact: true })).toBeVisible();
  state = 200;
  await refresh.click();
  await expect(inbox.getByRole("status")).toHaveText(
    "در گزارش این فیلتر پروندهٔ فعالی نیست.",
  );
  await expect(refresh).toBeFocused();
  state = 403;
  await page.keyboard.press("Enter");
  await expect(inbox.getByRole("alert")).toContainText(
    "دسترسی به پرونده‌ها تأیید نشد.",
  );
  await expect(inbox.getByRole("listitem")).toHaveCount(0);
  await expect(
    inbox.getByRole("link", { name: "باز کردن کارتابل کامل" }),
  ).toHaveCount(0);
  expect(reads.filter(({ endpoint }) => endpoint === "/overview")).toHaveLength(
    1,
  );
});

test("analyst sees genuine zero and unknown separately without privileged links or reads", async ({
  page,
}) => {
  const { reads, unexpected } = await fixture(page, {
    role: "analyst",
    permissions: ["overview.read", "policies.read"],
    overview: {
      json: {
        ...market,
        registered_businesses: null,
        published_businesses: "88",
        as_of: "invalid",
      },
    },
  });
  await page.goto("/");
  const view = metrics(page);
  await expect(view.getByText("نامشخص", { exact: true })).toHaveCount(2);
  await expect(view.getByText("۰", { exact: true })).toBeVisible();
  await expect(view.getByRole("status")).toContainText(
    "زمان گزارش نامشخص است.",
  );
  await expect(view.getByRole("link")).toHaveCount(0);
  await expect(queue(page)).toHaveCount(0);
  await expect(followUp(page).getByRole("link")).toHaveCount(1);
  await expect(followUp(page).getByRole("link")).toHaveAttribute(
    "href",
    "/policies/",
  );
  expect([...new Set(reads.map(({ endpoint }) => endpoint))].sort()).toEqual([
    "/overview",
    "/session",
  ]);
  expect(unexpected).toEqual([]);
});

test("stale snapshots show their own Tehran day and malformed queue is never an empty result", async ({
  page,
}) => {
  const { reads } = await fixture(page, {
    cases: () => ({
      json: { items: [], total: 2, next_cursor: "", as_of: PREVIOUS },
    }),
    overview: { json: { ...market, as_of: PREVIOUS } },
  });
  await page.goto("/");
  await expect(queue(page).getByRole("alert")).toContainText("پاسخ کامل نبود.");
  await expect(
    queue(page).getByText("در گزارش این فیلتر پروندهٔ فعالی نیست."),
  ).toHaveCount(0);
  const view = metrics(page);
  await expect(view.getByRole("status")).toContainText("گزارش قدیمی");
  await expect(view.locator("time")).toHaveAttribute("datetime", PREVIOUS);
  await view.getByRole("link", { name: "فهرست نوبت‌های این روز" }).click();
  await expect(page).toHaveURL(/\/bookings\/\?from=2026-12-05&to=2026-12-05$/);
  await expect
    .poll(() => reads.find(({ endpoint }) => endpoint === "/bookings")?.query)
    .toMatchObject({
      from: "2026-12-05",
      to: "2026-12-05",
    });
});

test("finance links enter the real review filter without pulling finance data into the dashboard", async ({
  page,
}) => {
  const { reads, unexpected } = await fixture(page, {
    role: "finance",
    permissions: ["finance.read", "cases.read", "policies.read"],
    asOf: PREVIOUS,
  });
  await page.goto("/");
  await expect(queue(page).getByText(/گزارش قدیمی/)).toBeVisible();
  await expect(metrics(page)).toHaveCount(0);
  const links = followUp(page);
  await expect(links.getByRole("link")).toHaveCount(3);
  await expect(
    links.getByRole("link", { name: /پرداخت‌های نیازمند بررسی/ }),
  ).toHaveAttribute("href", "/transactions/?status=review");
  expect(
    reads.filter(({ endpoint }) =>
      ["/overview", "/transactions", "/outgoing", "/notifications"].includes(
        endpoint,
      ),
    ),
  ).toEqual([]);
  await links
    .getByRole("link", { name: /بازپرداخت و برداشتِ نیازمند بررسی/ })
    .click();
  await expect(
    page.getByRole("combobox", { name: "وضعیت", exact: true }),
  ).toHaveValue("review");
  await expect
    .poll(() => reads.find(({ endpoint }) => endpoint === "/outgoing")?.query)
    .toMatchObject({ status: "review" });
  expect(unexpected).toEqual([]);
});

test("long data wraps in RTL, keyboard focus stays visible, and dark layouts fit phones and tablets", async ({
  page,
}, info) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.setViewportSize({ width: 320, height: 900 });
  await fixture(page);
  await page.goto("/");
  const inbox = queue(page);
  await expect(inbox.getByRole("listitem")).toHaveCount(5);
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
  await page.getByRole("button", { name: "حالت تیره" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  }
  await page.setViewportSize({ width: 320, height: 900 });
  await inbox.getByRole("button", { name: "تازه‌سازی پرونده‌ها" }).focus();
  await page.keyboard.press("Tab");
  const radio = inbox.getByRole("radio", { name: "همهٔ فعال" });
  await expect(radio).toBeFocused();
  expect(
    await radio.evaluate(
      (node) => getComputedStyle(node.nextElementSibling!).outlineStyle,
    ),
  ).toBe("solid");
  expect(
    await radio.evaluate(
      (node) => node.nextElementSibling!.getBoundingClientRect().height,
    ),
  ).toBeGreaterThanOrEqual(44);
  await page.screenshot({
    path: info.outputPath("dashboard-dark-320.png"),
    fullPage: true,
  });
});
