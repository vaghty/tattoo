import { test, expect } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { resolve, extname } from "node:path";
async function setup(
  page: import("@playwright/test").Page,
  role = "super_admin",
  signedIn = true,
) {
  const requests: { path: string; body: Record<string, unknown> }[] = [];
  await page.route("**/*", async (route) => {
    const u = new URL(route.request().url());
    if (u.pathname.startsWith("/v1/admin/")) {
      const send = (data: unknown, status = 200) =>
        route.fulfill({ status, json: data });
      const path = u.pathname.replace("/v1/admin", "");
      if (path === "/session")
        return send(
          signedIn
            ? {
                id: "staff_fixture",
                name: "نوید",
                role,
                permissions:
                  role === "super_admin"
                    ? ["agents.manage", "businesses.manage", "overview.read"]
                    : ["agent.overview.read"],
                expires_at: "2030-01-01T00:00:00Z",
                fresh_at: "2030-01-01T00:00:00Z",
                csrf_token: "fixture",
                purpose: "fixture access",
              }
            : { message: "ورود لازم است" },
          signedIn ? 200 : 401,
        );
      if (route.request().method() === "POST") {
        requests.push({ path, body: route.request().postDataJSON() });
        if (path === "/auth/password/verify")
          return send(
            {
              challenge_id: "fixture-challenge",
              expires_at: "2030-01-01T00:00:00Z",
              resend_at: "2030-01-01T00:00:00Z",
              enrollment_secret: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
            },
            201,
          );
        return send({ id: "created-fixture", changed: true });
      }
      if (
        path === "/agents" ||
        path.startsWith("/businesses?") ||
        path === "/customers"
      )
        return send({ items: [] });
      if (path === "/agent/wallet") return send({available_rial:"2970000",kyc:{state:"missing",iban_last4:""},kyc_enabled:true,payouts_enabled:true,transactions:[],outgoing:[]});
      if (path === "/agent/referrals") return send({items:[{code:"agent-test",url:"https://vaghty.com/login/?ref=agent-test",active:true}]});
      if (path === "/agent/overview")
        return send({
          name: "نماینده آزمون",
          assigned_businesses: 3,
          commission_status: "not_active",
        });
      if (path === "/overview")
        return send({
          as_of: "2026-11-14T10:00:00Z",
          registered_businesses: 5,
          published_businesses: 3,
          bookings_today: 12,
          completed_today: 7,
          cancelled_today: 1,
        });
      if (path === "/management/stats")
        return send({
          customers: 12,
          providers: 5,
          active_agents: 2,
          bookings_total: 20,
          paid_rial: "1200000",
          daily: [{ day: "2026-11-14", bookings: 12 }],
        });
      return send({ items: [], total: 0 });
    }
    const path = decodeURIComponent(u.pathname);
    const file = resolve(
      "out",
      "." + path + (path.endsWith("/") ? "index.html" : ""),
    );
    if (!file.startsWith(resolve("out") + "/")) return route.abort();
    try {
      const body = await readFile(file);
      const mime: Record<string, string> = {
        ".html": "text/html",
        ".js": "application/javascript",
        ".css": "text/css",
        ".json": "application/json",
        ".svg": "image/svg+xml",
        ".woff2": "font/woff2",
        ".txt": "text/plain",
      };
      return route.fulfill({
        body,
        contentType: mime[extname(file)] || "application/octet-stream",
      });
    } catch {
      return route.fulfill({ status: 404, body: "missing" });
    }
  });
  return requests;
}
test("password login presents first-use authenticator enrollment", async ({
  page,
}) => {
  await setup(page, "super_admin", false);
  await page.goto("/");
  await page.getByLabel("نام کاربری", { exact: true }).fill("founder");
  await page.getByLabel("گذرواژه", { exact: true }).fill("fixture-password");
  await page
    .getByRole("button", { name: /ادامه|ورود/ })
    .first()
    .click();
  await expect(
    page.getByRole("heading", { name: "راه‌اندازی رمزساز" }),
  ).toBeVisible();
  await expect(page.getByLabel("کد دومرحله‌ای", { exact: true })).toHaveCount(
    0,
  );
  await page.addScriptTag({ path: resolve("node_modules/jsqr/dist/jsQR.js") });
  await expect
    .poll(async () =>
      page.locator("canvas").evaluate((canvas: HTMLCanvasElement) => {
        const pixels = canvas
          .getContext("2d")!
          .getImageData(0, 0, canvas.width, canvas.height);
        return (
          window as unknown as {
            jsQR: (
              data: Uint8ClampedArray,
              w: number,
              h: number,
            ) => { data: string } | null;
          }
        ).jsQR(pixels.data, pixels.width, pixels.height)?.data;
      }),
    )
    .toBe(
      "otpauth://totp/Vaghty%3Afounder?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Vaghty&algorithm=SHA1&digits=6&period=30",
    );
  await page
    .getByRole("button", { name: "حساب را به رمزساز اضافه کردم" })
    .click();
  await expect(page.getByLabel("کد دومرحله‌ای", { exact: true })).toBeVisible();
});
test("agent sees own dashboard and account security only", async ({ page }) => {
  await setup(page, "marketing_agent");
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "داشبورد من" })).toBeVisible();
  await expect(page.getByText("کسب‌وکارهای منتسب به شما")).toBeVisible();
  await expect(page.getByRole("link", { name: "ساخت و مدیریت" })).toHaveCount(
    0,
  );
  await expect(page.getByRole("link", { name: "امنیت حساب" })).toBeVisible();
  await page.goto("/manage/");
  await expect(page.getByText("مجوز این بخش را ندارید.")).toBeVisible();
});
test("super admin can submit an agent and change own password", async ({
  page,
}) => {
  const requests = await setup(page);
  await page.goto("/manage/");
  await page
    .getByRole("button", { name: "نمایندگان بازاریابی", exact: true })
    .click();
  await page.getByLabel("نام", { exact: true }).fill("نماینده جدید");
  await page.getByLabel("نام کاربری", { exact: true }).fill("agent.new");
  await page.getByLabel("شمارهٔ موبایل", { exact: true }).fill("09120000001");
  await page.getByLabel("گذرواژهٔ اولیه").fill("fixture-password");
  await page.getByLabel("دلیل تغییر (حداقل ۸ نویسه)").fill("دعوت نماینده جدید");
  await page.getByRole("button", { name: "ذخیرهٔ نماینده" }).click();
  await expect(page.getByText("اطلاعات نماینده ذخیره شد.")).toBeVisible();
  expect(
    requests.some(
      (r) => r.path === "/agents" && r.body.username === "agent.new",
    ),
  ).toBeTruthy();
  await page.goto("/account/");
  await page.getByLabel("گذرواژهٔ فعلی").fill("fixture-old-password");
  await page
    .getByLabel("گذرواژهٔ جدید (حداقل ۸ نویسه)")
    .fill("fixture-new-password");
  await page.getByLabel("تکرار گذرواژهٔ جدید").fill("fixture-new-password");
  await page.getByRole("button", { name: "تغییر گذرواژه" }).click();
  await expect(page.getByText("گذرواژه تغییر کرد.")).toBeVisible();
});
