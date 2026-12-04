import { expect, test } from "@playwright/test";
import { premiumFixture } from "./helpers/premium-fixture";

const fixed = { id:"rev_test", rating:4, comment:"نظر آزمایشی", comment_hidden:false, verified_booking:false,
  created_at:"2026-11-22T09:00:00Z", updated_at:"2026-11-22T09:00:00Z", version:2, state:"active" };

test("mobile reviewer without a booking can repair a blocked comment, edit and withdraw it", async ({ page }) => {
  await premiumFixture(page);
  await page.setViewportSize({ width:320, height:800 });
  let review: typeof fixed | null = null;
  let version = 1;
  let reads = 0;
  let failed = false;
  await page.route("**/v1/public/businesses/arad/reviews?*", route => {
    reads++;
    return route.fulfill({ json:{ items:review ? [review] : [], count:review ? 1 : 0, average:review?.rating ?? 0, next_cursor:"" } });
  });
  await page.route("**/v1/customer/businesses/arad/review", async route => {
    const method = route.request().method();
    if (method === "GET") return route.fulfill({json:{ review, version }});
    expect(route.request().headers()["if-match"]).toBe('"' + version + '"');
    expect(route.request().headers()["idempotency-key"]).toBeTruthy();
    if (method === "DELETE") {
      review = null; version++;
      return route.fulfill({json:{version}});
    }
    const input = route.request().postDataJSON();
    if (!failed) {
      failed = true;
      return route.fulfill({status:400,json:{code:"reviews.comment_blocked",message:"متن نظر قابل انتشار نیست. لطفاً آن را بازبینی کن."}});
    }
    version++;
    review = { ...fixed, ...input, version };
    return route.fulfill({json:{version}});
  });
  await page.goto("/business/@arad");
  await expect(page.getByRole("tab", {name:"نظرها"})).toBeVisible();
  expect(reads).toBe(0);
  await page.getByRole("tab", {name:"نظرها"}).click();
  await expect(page.getByText("هنوز امتیازی ثبت نشده.", {exact:false})).toBeVisible();
  await page.getByRole("button",{name:"ثبت نظر",exact:true}).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("radio",{name:"۴ ستاره"}).check();
  await dialog.getByLabel("متن نظر (اختیاری)").fill("آزمون فیلتر");
  await dialog.getByRole("button",{name:"ثبت امتیاز",exact:true}).click();
  await expect(dialog.getByRole("alert")).toContainText("متن نظر قابل انتشار نیست");
  await expect(dialog.getByLabel("متن نظر (اختیاری)")).toHaveValue("آزمون فیلتر");
  await dialog.getByLabel("متن نظر (اختیاری)").fill("<b>نظر امن</b>");
  await dialog.getByRole("button",{name:"ثبت امتیاز",exact:true}).click();
  await expect(page.getByText("<b>نظر امن</b>", {exact:true})).toBeVisible();
  await expect(page.getByText("نوبت تأییدشده")).toHaveCount(0);
  await page.getByRole("button",{name:"ثبت نظر",exact:true}).click();
  await dialog.getByRole("radio",{name:"۵ ستاره"}).check();
  await dialog.getByRole("button",{name:"ذخیرهٔ تغییرات",exact:true}).click();
  await expect(page.locator(".review-summary")).toContainText("۵ از ۵");
  await page.getByRole("button",{name:"ثبت نظر",exact:true}).click();
  await dialog.getByRole("button",{name:"حذف نظر و امتیاز",exact:true}).click();
  await dialog.getByRole("button",{name:"تأیید حذف نظر",exact:true}).click();
  await expect(page.getByText("هنوز امتیازی ثبت نشده.", {exact:false})).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth+1)).toBe(true);
});

test("business owner hides the comment while the verified rating remains public", async ({ page }) => {
  await premiumFixture(page);
  await page.setViewportSize({width:390,height:844});
  let hidden = false;
  await page.route("**/v1/provider/reviews?*", route => route.fulfill({json:{
    items:[{...fixed, verified_booking:true, ...(hidden ? {comment:"",comment_hidden:true,version:3} : {})}],
    count:1,average:4,next_cursor:"",
  }}));
  await page.route("**/v1/provider/reviews/rev_test/hide", async route => {
    expect(route.request().headers()["if-match"]).toBe('"2"');
    expect(route.request().postDataJSON()).toEqual({reason:"دلیل آزمون ثبت‌شده"});
    hidden = true;
    return route.fulfill({json:{version:3}});
  });
  await page.goto("/provider/profile/");
  await page.getByRole("button",{name:"مدیریت نظرها",exact:true}).click();
  const dialog=page.getByRole("dialog");
  await expect(dialog.getByText("نوبت تأییدشده")).toBeVisible();
  await dialog.getByRole("button",{name:"پنهان‌کردن متن",exact:true}).click();
  await dialog.getByLabel("دلیل پنهان‌کردن متن").fill("دلیل آزمون ثبت‌شده");
  await dialog.getByRole("button",{name:"تأیید پنهان‌کردن",exact:true}).click();
  await expect(dialog.getByText("متن این نظر پنهان شده است.",{exact:false})).toBeVisible();
  await expect(dialog.getByText("نظر آزمایشی")).toHaveCount(0);
  await expect(dialog.locator(".review-summary")).toContainText("۴ از ۵");
});
