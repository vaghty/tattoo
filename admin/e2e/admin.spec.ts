import { test, expect, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { extname, resolve } from "node:path";

// Deliberately isolated browser fixtures. Production contains no demo dataset
// or bypass. Backend authorization is independently proven by Go/PG tests.
const session = {
  id: "adm_fixture",
  name: "همکار آزمون",
  role: "super_admin",
  profile_corrections_enabled: true,
  permissions: [
    "overview.read",
    "businesses.read",
    "businesses.manage",
    "businesses.profile.write",
    "subscription.read",
    "observability.read",
    "customers.read",
    "bookings.read",
    "cases.read",
    "cases.write",
    "cases.assign",
    "audit.read",
    "staff.read",
    "staff.revoke",
    "notifications.read",
    "finance.read",
    "policies.read",
  ],
  expires_at: "2030-10-21T13:00:00Z",
  fresh_at: "2030-10-21T12:45:00Z",
  csrf_token: "fixture-csrf",
  purpose: "بررسی نوبت‌های آزمون",
};
const business = {
  id: "biz_fixture",
  version: 7,
  name: "آرایشگاه آزمون",
  username: "fixture_barber",
  custom_subdomain: {
    label: "fixture-studio",
    enabled: true,
    routing_status: "configured",
  },
  neighborhood: "محلهٔ آزمون",
  published: true,
  created_at: "2026-10-21T10:00:00Z",
  profile: {
    owner_name: "مالک آزمون",
    address: "نشانی آزمون",
    neighborhood: "محلهٔ آزمون",
  },
  services: [
    {
      id: "svc_fixture",
      name: "کوتاهی مو",
      price_rial: "2500000",
      duration_minutes: 30,
      deposit_percent: 0,
    },
  ],
  week: [],
  exceptions: [],
};
const booking = {
  id: "apt_fixture",
  business_id: business.id,
  business_name: business.name,
  customer_id: "cus_fixture",
  customer_name: "مشتری آزمون",
  service_name: "کوتاهی مو",
  services: business.services,
  status: "confirmed",
  price_rial: "2500000",
  online_rial: "0",
  offline_rial: "0",
  payment_status: "none",
  payment_mode: "manual",
  starts_at: "2026-10-22T06:30:00Z",
  ends_at: "2026-10-22T07:00:00Z",
  created_at: "2026-10-21T10:00:00Z",
  source: "manual",
  terms: {
    policy_version: "free-wallet-v1",
    deposit_rial: "0",
    prepayment_rial: "0",
    guarantee_rial: "0",
  },
  timeline: [],
};
async function fixture(
  page: Page,
  options: {
    signedOut?: boolean;
    deny?: boolean;
    unavailable?: boolean;
    unknownCase?: boolean;
    role?: string;
  } = {},
) {
  const securityHeaders = JSON.parse(
    await readFile(".build/headers.json", "utf8"),
  );
  let signedIn = !options.signedOut,
    caseAttempts = 0;
  const writes: { key: string | undefined; body: unknown }[] = [];
  let caseRecord = {
    id: "case_fixture",
    version: 1,
    title: "پیگیری مشکل نوبت",
    category: "booking",
    priority: "urgent",
    status: "open",
    owner_id: session.id,
    owner_name: session.name,
    entity_type: "bookings",
    entity_id: booking.id,
    due_at: null,
    created_at: booking.created_at,
    updated_at: booking.created_at,
    events: [
      {
        id: "cevt_fixture",
        action: "created",
        reason: "شواهد اولیهٔ آزمون ثبت شد",
        actor_name: session.name,
        created_at: booking.created_at,
      },
    ],
  };
  const p =
    options.role === "finance"
      ? {
          ...session,
          role: "finance",
          permissions: [
            "finance.read",
            "cases.read",
            "cases.write",
            "policies.read",
          ],
        }
      : session;
  await page.route("**/*", async (route) => {
    const url = new URL(route.request().url()),
      path = url.pathname;
    if (path.startsWith("/v1/admin/")) {
      const send = (data: unknown, status = 200) =>
        route.fulfill({
          status,
          json: data,
          headers: { "cache-control": "no-store" },
        });
      if (options.unavailable)
        return send(
          {
            code: "admin.unavailable",
            message: "دسترسی مدیریت در این محیط فعال نشده است.",
          },
          503,
        );
      if (path.endsWith("/auth/otp/request"))
        return send(
          {
            challenge_id: "aotp_fixture",
            expires_at: new Date(Date.now() + 120000).toISOString(),
            resend_at: new Date().toISOString(),
          },
          201,
        );
      if (path.endsWith("/auth/password/verify")) {
        const input = route.request().postDataJSON();
        if (
          input.username !== "fixture_admin" ||
          input.password !== "Isolated-fixture-password-9382"
        )
          return send(
            {
              code: "admin.invalid_credentials",
              message: "نام کاربری یا گذرواژه معتبر نیست.",
            },
            401,
          );
        return send(
          {
            challenge_id: "aotp_password_fixture",
            expires_at: new Date(Date.now() + 120000).toISOString(),
            resend_at: new Date().toISOString(),
          },
          201,
        );
      }
      if (path.endsWith("/auth/otp/verify")) return send({ next: "totp" });
      if (path.endsWith("/auth/totp/verify")) {
        signedIn = true;
        return send(p);
      }
      if (path.endsWith("/auth/logout")) {
        signedIn = false;
        return send({ logged_out: true });
      }
      if (!signedIn)
        return send(
          { code: "admin.session_expired", message: "برای ادامه وارد شوید." },
          401,
        );
      if (path.endsWith("/session")) return send(p);
      if (options.deny)
        return send(
          {
            code: "admin.permission_denied",
            message: "مجوز این عملیات را ندارید.",
            request_id: "req_denied_fixture",
          },
          403,
        );
      if (path.endsWith("/monitoring/overview"))
        return send({status: "unavailable", observed_at: booking.created_at, metrics: {}});
      if (path.endsWith("/" + business.id + "/profile") && route.request().method() === "PATCH") {
        writes.push({key:route.request().headers()["idempotency-key"],body:route.request().postDataJSON()});
        return send({id:business.id,version:8,request_id:"req_profile_fixture"});
      }
      if (path.endsWith("/" + business.id + "/subscriptions"))
        return send({items: [], next_cursor: "", total: 0});
      if (path.endsWith("/overview"))
        return send({
          as_of: booking.created_at,
          registered_businesses: 1,
          published_businesses: 1,
          bookings_today: 1,
          completed_today: 0,
          cancelled_today: 0,
        });
      if (path.endsWith("/businesses/" + business.id)) return send(business);
      if (path.endsWith("/bookings/" + booking.id)) return send(booking);
      if (path.endsWith("/cases/" + caseRecord.id + "/actions")) {
        const body = route.request().postDataJSON();
        writes.push({
          key: route.request().headers()["idempotency-key"],
          body,
        });
        caseRecord = {
          ...caseRecord,
          version: caseRecord.version + 1,
          status: body.action === "resolve" ? "resolved" : caseRecord.status,
          events: [
            ...caseRecord.events,
            {
              id: "cevt_next",
              action: body.action,
              reason: body.reason,
              actor_name: session.name,
              created_at: booking.created_at,
            },
          ],
        };
        return send({
          id: caseRecord.id,
          version: caseRecord.version,
          status: caseRecord.status,
        });
      }
      if (path.endsWith("/cases/" + caseRecord.id)) return send(caseRecord);
      if (path.endsWith("/cases") && route.request().method() === "POST") {
        const body = route.request().postDataJSON();
        writes.push({
          key: route.request().headers()["idempotency-key"],
          body,
        });
        caseAttempts++;
        caseRecord = { ...caseRecord, ...body };
        if (options.unknownCase && caseAttempts === 1)
          return route.abort("failed");
        return send({ id: caseRecord.id, version: 1 });
      }
      if (path.endsWith("/businesses"))
        return send({
          items: [business],
          total: 1,
          next_cursor: url.searchParams.get("cursor") ? "" : "biz_next",
          as_of: booking.created_at,
        });
      if (path.endsWith("/bookings"))
        return send({
          items: [booking],
          total: 1,
          next_cursor: "",
          as_of: booking.created_at,
        });
      if (path.endsWith("/cases"))
        return send({
          items: [caseRecord],
          total: 1,
          next_cursor: "",
          as_of: booking.created_at,
        });
      if (path === "/v1/admin/management/stats")
        return send({
          customers: 12, providers: 5, active_agents: 2, bookings_total: 20,
          paid_rial: "1200000", daily: [{ day: "2026-11-14", bookings: 12 }],
        });
      if (path.endsWith("/policies"))
        return send({
          policy_version: "free-wallet-v1",
          commission_rial: "0",
          booking_fee_rial: "0",
          customer_penalty_rial: "0",
          source: "docs/free-wallet-sms.md",
        });
      if (path.endsWith("/search"))
        return send({
          businesses: { items: [business], total: 1 },
          bookings: { items: [booking], total: 1 },
        });
      return send({
        items: [],
        total: 0,
        next_cursor: "",
        as_of: booking.created_at,
      });
    }
    if (url.origin !== "https://admin.fixture.test") return route.abort();
    const file = resolve(
      "out",
      "." + decodeURIComponent(path) + (path.endsWith("/") ? "index.html" : ""),
    );
    if (!file.startsWith(resolve("out") + "/")) return route.abort();
    const types: Record<string, string> = {
      ".html": "text/html",
      ".js": "text/javascript",
      ".css": "text/css",
      ".txt": "text/plain",
      ".woff2": "font/woff2",
      ".svg": "image/svg+xml",
    };
    try {
      return route.fulfill({
        body: await readFile(file),
        contentType: types[extname(file)] || "application/octet-stream",
        headers: securityHeaders,
      });
    } catch {
      return route.fulfill({
        status: 404,
        body: "fixture export file missing",
      });
    }
  });
  return {
    writes,
    expire: () => {
      signedIn = false;
    },
  };
}
test("phone OTP then TOTP and purpose establish the operator UI", async ({
  page,
}) => {
  await fixture(page, { signedOut: true });
  await page.goto("/");
  await page.getByRole("button", { name: "ورود با پیامک و رمزساز" }).click();
  await page.getByLabel("شمارهٔ موبایل").fill("09123456789");
  await page.getByRole("button", { name: "دریافت کد ورود" }).click();
  await page.getByLabel("کد پیامک", { exact: true }).fill("123456");
  await page.getByRole("button", { name: "تأیید و ادامه" }).click();
  await expect(
    page.getByRole("heading", { name: "کد برنامهٔ رمزساز" }),
  ).toBeVisible();
  await page.getByLabel("کد دومرحله‌ای", { exact: true }).fill("654321");
  await page.getByLabel("هدف دسترسی").fill("بررسی نوبت‌های ثبت‌شدهٔ امروز");
  await page.getByRole("button", { name: "ورود به مدیریت" }).click();
  await expect(
    page.getByRole("heading", { name: "نمای عملیات" }),
  ).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
});
test("browser address prompts for credentials and still requires enrolled MFA", async ({
  page,
}) => {
  await fixture(page, { signedOut: true });
  await page.goto("/bookings/");
  await expect(page.getByRole("table")).toHaveCount(0);
  await page.getByLabel("نام کاربری", { exact: true }).fill("fixture_admin");
  await page.getByLabel("گذرواژه", { exact: true }).fill("wrong-password");
  await page.getByRole("button", { name: "تأیید اطلاعات ورود" }).click();
  await expect(
    page
      .getByRole("alert")
      .filter({ hasText: "نام کاربری یا گذرواژه معتبر نیست" }),
  ).toBeVisible();
  await page
    .getByLabel("گذرواژه", { exact: true })
    .fill("Isolated-fixture-password-9382");
  await page.getByRole("button", { name: "تأیید اطلاعات ورود" }).click();
  await expect(
    page.getByRole("heading", { name: "کد برنامهٔ رمزساز" }),
  ).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);
  await expect(page.getByLabel("گذرواژه", { exact: true })).toHaveCount(0);
  await page.getByLabel("کد دومرحله‌ای", { exact: true }).fill("654321");
  await page.getByLabel("هدف دسترسی").fill("بررسی نوبت‌های ثبت‌شدهٔ امروز");
  await page.getByRole("button", { name: "ورود به مدیریت" }).click();
  await expect(page.getByRole("table")).toBeVisible();
});
test("business directory to booking snapshot and exact money", async ({
  page,
}) => {
  await fixture(page);
  await page.goto("/businesses/");
  await page.getByRole("link", { name: business.name, exact: true }).click();
  await expect(
    page.getByRole("heading", { name: business.name, exact: true }),
  ).toBeVisible();
  await page.getByRole("link", { name: "مشاهدهٔ نوبت‌ها" }).click();
  await page.getByRole("link", { name: "کوتاهی مو", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "کوتاهی مو", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("free-wallet-v1", { exact: true })).toBeVisible();
  await expect(page.getByText("۲۵۰٬۰۰۰ تومان").first()).toBeVisible();
  await expect(page.getByText("۲٬۵۰۰٬۰۰۰").first()).toBeVisible();
  await page.screenshot({
    path: "test-results/booking-desktop.png",
    fullPage: true,
  });
});
test("uncertain case submission retries the same command and keeps evidence", async ({
  page,
}) => {
  const f = await fixture(page, { unknownCase: true });
  await page.goto("/bookings/show/?id=apt_fixture");
  await page.getByRole("button", { name: "ثبت پرونده", exact: true }).click();
  await page.getByLabel("عنوان", { exact: true }).fill("پیگیری مشکل نوبت");
  await page
    .getByLabel("شرح و دلیل پیگیری")
    .fill("بررسی گزارش مشتری با شواهد اولیه");
  await page.getByRole("button", { name: "تأیید و ثبت پرونده" }).click();
  await expect(
    page.getByRole("button", { name: "بررسی نتیجه با همان درخواست" }),
  ).toBeVisible();
  await expect(page.getByLabel("عنوان", { exact: true })).toBeDisabled();
  await expect(
    page.getByRole("button", { name: "بستن", exact: true }),
  ).toBeDisabled();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "hidden",
    });
    document.dispatchEvent(new Event("visibilitychange"));
  });
  await expect(page.getByRole("dialog")).not.toBeVisible();
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "visible",
    });
    document.dispatchEvent(new Event("visibilitychange"));
  });
  await expect(page.getByRole("dialog")).toBeVisible();
  await page
    .getByRole("button", { name: "بررسی نتیجه با همان درخواست" })
    .click();
  await expect(page).toHaveURL(/cases\/show/);
  expect(f.writes).toHaveLength(2);
  expect(f.writes[0]).toEqual(f.writes[1]);
  await page
    .getByRole("combobox", { name: "اقدام", exact: true })
    .selectOption("resolve");
  await page
    .getByLabel("دلیل، شواهد یا نتیجه")
    .fill("بررسی انجام شد و نتیجهٔ مستند در پرونده ثبت شد");
  await page.getByRole("button", { name: "تأیید و ثبت اقدام" }).click();
  await expect(page.getByText("حل‌شده", { exact: true })).toBeVisible();
});
test("permissions hide restricted modules and direct access is denied", async ({
  page,
}) => {
  await fixture(page, { role: "finance" });
  await page.goto("/businesses/");
  await expect(
    page.getByRole("heading", { name: "دسترسی محدود است" }),
  ).toBeVisible();
  await expect(
    page.getByRole("navigation").getByRole("link", { name: "کسب‌وکارها" }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("navigation").getByRole("link", { name: "تراکنش‌ها" }),
  ).toBeVisible();
});
test("API denial, unavailable metrics, and session loss remain distinct", async ({
  page,
}) => {
  const f = await fixture(page, { deny: true });
  await page.goto("/bookings/");
  await expect(page.getByText("مجوز این عملیات را ندارید.")).toBeVisible();
  await expect(page.getByText("رکوردی ثبت نشده است")).toHaveCount(0);
  f.expire();
  await page.getByRole("button", { name: "تازه‌سازی فهرست" }).click();
  await expect(
    page.getByRole("heading", { name: "به مرکز عملیات وارد شوید" }),
  ).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);
});
test("mobile navigation, dark theme and reduced motion render without page overflow", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await fixture(page);
  await page.goto("/businesses/");
  await expect(page.getByRole("table")).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "باز کردن منو" }).click();
  await page
    .getByRole("navigation")
    .getByRole("link", { name: "نوبت‌ها", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "نوبت‌ها", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "حالت تیره" }).click();
  await expect(page.locator(".admin-shell")).toHaveAttribute(
    "data-theme",
    "dark",
  );
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page.getByRole("button", { name: "حالت روشن" })).toBeVisible();
  await page.screenshot({
    path: "test-results/mobile-dark.png",
    fullPage: true,
  });
});
test("pagination cursor and Jalali date validation are operational", async ({
  page,
}) => {
  await fixture(page);
  await page.goto("/businesses/");
  await expect(page.getByRole("table")).toBeVisible();
  await page.getByRole("button", { name: "صفحهٔ بعد" }).click();
  await expect(page.getByText("صفحهٔ ۲", { exact: true })).toBeVisible();
  await page.goto("/bookings/");
  await page.getByLabel("از تاریخ جلالی").fill("۱۴۰۵/۱۳/۴۰");
  await page.getByRole("button", { name: "اعمال", exact: true }).click();
  await expect(
    page.getByRole("alert").filter({ hasText: "بازهٔ جلالی معتبر" }),
  ).toBeVisible();
});

test("dialog keyboard access and RTL layout fit small phones and tablets", async ({
  page,
}) => {
  await fixture(page);
  for (const width of [320, 768]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/cases/");
    await expect(page.getByRole("table")).toBeVisible();
    await page.getByRole("button", { name: "ثبت پرونده", exact: true }).click();
    await expect(page.getByRole("dialog")).toBeVisible();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).not.toBeVisible();
  }
});

test("closed mobile menu is absent from focus order and Escape restores focus", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 760 });
  await fixture(page);
  await page.goto("/businesses/");
  await expect(page.getByRole("table")).toBeVisible();
  // The modal intentionally hides the background trigger from the accessibility tree.
  const trigger = page.getByRole("button", {
    name: "باز کردن منو",
    exact: true,
    includeHidden: true,
  });
  await expect(
    page.getByRole("navigation", { name: "بخش‌های مدیریت" }),
  ).toHaveCount(0);
  await trigger.click();
  await expect(trigger).toHaveAttribute("aria-expanded", "true");
  const menu = page.getByRole("dialog");
  await expect(menu).toBeVisible();
  for (let index = 0; index < 18; index++) {
    await page.keyboard.press("Tab");
    expect(
      await menu.evaluate((element) =>
        element.contains(document.activeElement),
      ),
    ).toBe(true);
  }
  await page.keyboard.press("Escape");
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await page.screenshot({
    path: info.outputPath("admin-navigation-search-320.png"),
    fullPage: true,
  });
});

test("access checks coalesce focus and visibility and hide private content until verified", async ({
  page,
}) => {
  await fixture(page);
  let calls = 0,
    release: () => void = () => {};
  let pause = false;
  await page.route("**/v1/admin/session", async (route) => {
    calls++;
    if (pause)
      await new Promise<void>((resolve) => {
        release = resolve;
      });
    await route.fulfill({ status: 200, json: session });
  });
  await page.goto("/businesses/");
  await expect(
    page.getByRole("link", { name: business.name, exact: true }),
  ).toBeVisible();
  const initial = calls;
  pause = true;
  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "hidden",
    });
    document.dispatchEvent(new Event("visibilitychange"));
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      value: "visible",
    });
    document.dispatchEvent(new Event("visibilitychange"));
    window.dispatchEvent(new Event("focus"));
  });
  await expect(
    page.getByText("در حال بررسی دسترسی…", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: business.name, exact: true }),
  ).toBeHidden();
  await expect.poll(() => calls).toBe(initial + 1);
  release();
  await expect(
    page.getByRole("link", { name: business.name, exact: true }),
  ).toBeVisible();
  expect(calls).toBe(initial + 1);
});
test("a stalled initial access check ends with a retry instead of an endless spinner", async ({
  page,
}) => {
  await fixture(page);
  await page.route("**/v1/admin/session", () => new Promise(() => {}));
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "بررسی دوباره", exact: true }),
  ).toBeVisible({ timeout: 8000 });
  await expect(
    page.getByText("در حال بررسی دسترسی…", { exact: true }),
  ).toBeHidden();
});

test("business workspace opens the selected editable record and grant history", async ({page}) => {
  const writes = await fixture(page);
  await page.goto("/businesses/show/?id=" + business.id);
  await expect(page.getByText("fixture-studio", { exact: true })).toBeVisible();
  await expect(
    page.getByText("مسیریابی در برنامه فعال است", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", {name:"ویرایش کسب‌وکار"}).click();
  await expect(page.getByLabel("نام کسب‌وکار", {exact:true})).toHaveValue(business.name);
  await expect(page.getByText("سابقه‌ای ثبت نشده است.")).toBeVisible();
  await expect(page.getByRole("button", {name:"کسب‌وکار جدید"})).toHaveCount(0);
  await page.getByLabel("نام کسب‌وکار", {exact:true}).fill("نام اصلاح‌شده");
  await page.getByLabel("دلیل اصلاح").fill("اصلاح نام عمومی کسب‌وکار");
  await page.getByRole("button", {name:"تأیید و ثبت اصلاح"}).click();
  await expect(page.getByRole("link",{name:"مشاهدهٔ سابقه"})).toHaveAttribute("href","/audit/?q=req_profile_fixture");
  expect(writes.writes.at(-1)?.body).toMatchObject({field:"name",value:"نام اصلاح‌شده",version:7});
  await page.screenshot({path:"test-results/business-workspace.png",fullPage:true});
});

test("monitoring outage preserves empty metrics", async ({page}) => {
  await fixture(page);
  await page.goto("/monitoring/");
  await expect(page.getByText("دادهٔ پایش در دسترس نیست")).toBeVisible();
  const missingMetrics = [
    "خطاهای ۵xx (درصد)", "درخواست در ثانیه", "صدک ۵۰ (ثانیه)", "صدک ۹۵ (ثانیه)", "صدک ۹۹ (ثانیه)",
    "api-a", "api-b", "مصرف پردازنده (درصد)", "حافظهٔ در دسترس (درصد)", "فضای آزاد دیسک (درصد)",
    "آخرین نمونهٔ پردازشگر",
  ];
  for (const label of missingMetrics) {
    await expect(page.locator("dl > div").filter({has: page.getByText(label, {exact:true})}).locator("dd")).toHaveText("داده‌ای نیست");
  }
  await expect(page.getByText("داده‌ای نیست", {exact:true})).toHaveCount(missingMetrics.length);
  await page.screenshot({path:"test-results/monitoring-unavailable.png",fullPage:true});
});
