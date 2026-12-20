import { test, expect } from "@playwright/test";
import { premiumFixture } from "./helpers/premium-fixture";

for (const kind of ["salon", "tattoo"]) {
  test("unpaid registration " + kind, async ({ page }) => {
    await page.emulateMedia({colorScheme:kind==="salon"?"light":"dark"});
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
    const action = page.getByRole("button", { name: "ثبت و ادامه به اشتراک" });
    await expect(action).toBeEnabled();
    const tokens = await action.evaluate(button => {
      const css = getComputedStyle(button);
      function luminance(color: string) {
        const [r,g,b] = color.match(/\d+/g)!.map(Number).map(n => n/255)
          .map(c => c <= 0.04045 ? c/12.92 : ((c+0.055)/1.055)**2.4);
        return 0.2126*r + 0.7152*g + 0.0722*b;
      }
      function duration(key: string) {
        const value = css.getPropertyValue(key).trim();
        if (!/^([0-9]*\.)?[0-9]+m?s$/.test(value)) throw new Error('Invalid duration '+key);
        return parseFloat(value)*(value.endsWith('ms')?1:1000);
      }
      const a = luminance(css.backgroundColor), b = luminance(css.color);
      return {
        contrast: (Math.max(a,b)+0.05)/(Math.min(a,b)+0.05),
        sizes: [css.getPropertyValue('--nav-height').trim(),duration('--motion-press'),duration('--motion-sheet')],
      };
    });
    expect(tokens.sizes).toEqual(['68px',80,320]);
    expect(tokens.contrast).toBeGreaterThanOrEqual(4.5);
    await action.click();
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

test('offers retry preserves registration across closure, empty response and refresh',async({page})=>{
 await page.setViewportSize({width:320,height:680});
 await premiumFixture(page);
 let reads=0;
 const writes:unknown[]=[];
 await page.route('**/v1/provider/workspace',r=>r.fulfill({status:403,json:{code:'provider.business_required',message:'ثبت کسب‌وکار'}}));
 await page.route('**/v1/provider/subscription/offers',r=>{
  reads++;
  if(reads===1)return r.fulfill({status:503,json:{code:'temporary',message:'unavailable'}});
  return r.fulfill({json:{sales_enabled:reads!==2,items:reads<4?[]:[{id:'one',paid_months:1,price_rial:'9900000'}]}});
 });
 await page.route('**/v1/provider/enrollment',r=>{
  writes.push(r.request().postDataJSON());
  return r.fulfill({json:{business_id:'biz_sample',next_action:'payment_required'}});
 });
 await page.goto('/provider/services/');
 const name=page.getByLabel('نام کسب‌وکار');
 const type=page.getByRole('radio',{name:/هنرمند/});
 await type.check();
 await name.fill('استودیو نیلی');
 const retry=page.getByRole('button',{name:'بررسی دوباره'});
 const submit=page.getByRole('button',{name:'ثبت و ادامه به اشتراک'});
 for(const message of ['دریافت دوره‌ها انجام نشد','فروش اشتراک موقتاً بسته است','دوره‌ای برای انتخاب وجود ندارد']){
  await expect(page.getByText(message,{exact:false})).toBeVisible();
  await expect(submit).toBeDisabled();
  await expect(type).toBeChecked();
  await expect(name).toHaveValue('استودیو نیلی');
  await retry.click();
 }
 await expect(submit).toBeEnabled();
 await page.reload();
 await expect(type).toBeChecked();
 await expect(name).toHaveValue('استودیو نیلی');
 expect(writes).toEqual([]);
 await expect(submit).toBeEnabled();
 await submit.evaluate(button=>{(button as HTMLButtonElement).click();(button as HTMLButtonElement).click()});
 await expect(page).toHaveURL(/provider\/subscription/);
 expect(writes).toEqual([{name:'استودیو نیلی',business_type:'tattoo'}]);
 expect(await page.evaluate(()=>Object.keys(sessionStorage).filter(k=>k.startsWith('draft:enroll:')))).toEqual([]);
});

test('ambiguous enrollment retries only the frozen business choice',async({page})=>{
 await premiumFixture(page);
 const writes:{key:string;body:string}[]=[];
 await page.route('**/v1/provider/workspace',r=>r.fulfill({status:403,json:{code:'provider.business_required',message:'ثبت کسب‌وکار'}}));
 await page.route('**/v1/provider/subscription/offers',r=>r.fulfill({json:{
  sales_enabled:true,items:[{id:'one',paid_months:1,price_rial:'9900000'}]
 }}));
 await page.route('**/v1/provider/enrollment',r=>{
  writes.push({key:r.request().headers()['idempotency-key'],body:r.request().postData()!});
  if(writes.length===1)return r.abort();
  return r.fulfill({json:{business_id:'biz_sample',next_action:'payment_required'}});
 });
 await page.goto('/provider/');
 await page.getByRole('radio',{name:/سالن زیبایی/}).check();
 const name=page.getByLabel('نام کسب‌وکار');
 await name.fill('نیلی');
 await page.getByRole('button',{name:'ثبت و ادامه به اشتراک'}).click();
 const retry=page.getByRole('button',{name:'بررسی نتیجهٔ ثبت'});
 await expect(retry).toBeVisible();
 await expect(name).toBeDisabled();
 await expect(page.getByRole('radio',{name:/هنرمند/})).toBeDisabled();
 expect(writes).toHaveLength(1);
 await retry.click();
 await expect(page).toHaveURL(/provider\/subscription/);
 expect(writes[0].key).toBeTruthy();
 expect(writes).toEqual([writes[0],writes[0]]);
});
