import { test, expect } from "@playwright/test";
import { premiumFixture } from "./helpers/premium-fixture";

for (const kind of ["salon", "tattoo"]) {
  test("unpaid registration " + kind, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await premiumFixture(page);
    await page.route("**/v1/provider/workspace", (r) =>
      r.fulfill({
        status: 403,
        json: {
          code: "provider.business_required",
          message: "ثبت کسب‌وکار",
          request_id: "fixture",
        },
      }),
    );
    await page.route("**/v1/provider/subscription/offers", (r) =>
      r.fulfill({
        json: {
          sales_enabled: true,
          items: [{ id: "sample", paid_months: 1, price_rial: "9900000" }],
        },
      }),
    );
    let saved: unknown;
    await page.route("**/v1/provider/enrollment", (r) => {
      saved = r.request().postDataJSON();
      return r.fulfill({
        json: { business_id: "biz_sample", next_action: "payment_required" },
      });
    });
    await page.goto("/provider/services/");
    await expect(
      page.getByRole("heading", { name: "ثبت کسب‌وکار" }),
    ).toBeVisible();
    await expect(page.getByText("افزودن خدمت")).toHaveCount(0);
    await page
      .getByRole("radio", { name: kind === "salon" ? /سالن زیبایی/ : /هنرمند/ })
      .check();
    await page.getByLabel("نام کسب‌وکار").fill("نمونه");
    await page.getByRole("button", { name: "ثبت و ادامه به اشتراک" }).click();
    await expect(page).toHaveURL(/provider\/subscription/);
    expect(saved).toEqual({ name: "نمونه", business_type: kind });
  });
}

test("expiry removes an already loaded workspace and allows renewal", async ({
  page,
}) => {
  await premiumFixture(page);
  await page.goto("/provider/services/");
  await expect(
    page.getByRole("heading", { name: "خدمات و قیمت‌ها" }),
  ).toBeVisible();
  await page.route("**/v1/provider/workspace", (r) =>
    r.fulfill({
      status: 403,
      json: {
        code: "provider.subscription_required",
        message: "اشتراک",
        request_id: "fixture",
      },
    }),
  );
  await page.evaluate(() =>
    document.dispatchEvent(new Event("visibilitychange")),
  );
  await expect(page.getByRole("link", { name: /خرید، تمدید/ })).toBeVisible();
  await expect(page.getByText("افزودن خدمت")).toHaveCount(0);
});
