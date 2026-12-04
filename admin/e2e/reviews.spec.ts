import { expect, test, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { extname, resolve } from "node:path";

async function install(page: Page, allowed: boolean) {
  const calls: { method: string; path: string; body: Record<string, unknown> | null; version?: string; key?: string }[] = [];
  let rule: { id: string; phrase: string; version: number; enabled: boolean } | null = null;
  let fresh = false;
  await page.route("**/*", async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith("/v1/admin/")) {
      const r = route.request();
      const send = (json: unknown, status = 200) => route.fulfill({ json, status });
      if (path === "/v1/admin/session") return send({ id:"staff-fixture", name:"کاربر آزمون",role:allowed?"super_admin":"support",
        permissions:allowed?["reviews.manage"]:["cases.read"], expires_at:"2099-12-31T12:00:00Z", fresh_at:"2026-01-01T00:00:00Z", csrf_token:"fixture-token",purpose:"fixture" });
      calls.push({ method:r.method(),path,body:r.postDataJSON(),version:r.headers()["if-match"],key:r.headers()["idempotency-key"] });
      if (path === "/v1/admin/auth/step-up") {fresh=true;return send({fresh:true});}
      if (path === "/v1/admin/reviews/blocklist" && r.method() === "GET") return send({items:rule?[rule]:[]});
      if (path === "/v1/admin/reviews/blocklist") {
        expect(r.headers()["x-csrf-token"]).toBe("fixture-token");
        if (!fresh) return send({code:"admin.fresh_auth_required",message:"ابتدا ورود دومرحله‌ای را دوباره تأیید کنید."},403);
        if (!rule) rule={id:"rule-fixture",phrase:r.postDataJSON().phrase,enabled:true,version:2};
        else rule={...rule,enabled:r.postDataJSON().enabled,version:rule.version+1};
        return send({version:rule.version});
      }
      return send({items:[]});
    }
    const root=resolve("out"), file=resolve(root,"."+path+(path.endsWith("/")?(route.request().headers().rsc?"index.txt":"index.html"):""));
    if (!file.startsWith(root+"/")) return route.abort();
    const mime: Record<string,string>={".html":"text/html",".txt":"text/x-component",".js":"application/javascript",".css":"text/css",".woff2":"font/woff2",".svg":"image/svg+xml",".json":"application/json"};
    try {return await route.fulfill({body:await readFile(file),contentType:mime[extname(file)]??"application/octet-stream"});}
    catch {return route.fulfill({status:404,body:"not found"});}
  });
  return calls;
}

test("administrative moderation is unavailable without the dedicated role permission",async({page})=>{
  const calls=await install(page,false);
  await page.goto("/reviews/");
  await expect(page.getByText("مجوز مدیریت نظرها را ندارید.")).toBeVisible();
  expect(calls.some(r=>r.path.includes("/reviews/"))).toBe(false);
});
test("admin adds and deactivates the global entry with a reason and fresh MFA",async({page})=>{
  await page.setViewportSize({width:390,height:844});
  const calls=await install(page,true);
  await page.goto("/reviews/");
  await page.getByLabel("واژه یا عبارت").fill("عبارت آزمایشی");
  await page.getByLabel("دلیل تغییر").fill("دلیل آزمون ثبت‌شده");
  await page.getByRole("button",{name:"ثبت واژهٔ مسدود"}).click();
  await expect(page.getByRole("alert").filter({hasText:"ورود دومرحله‌ای"})).toBeVisible();
  await page.getByText("تأیید دوبارهٔ دسترسی حساس",{exact:true}).click();
  await page.getByLabel("کد رمزساز").fill("123456");
  await page.getByRole("button",{name:"تأیید",exact:true}).click();
  await expect(page.getByText("دسترسی تأیید شد.")).toBeVisible();
  await page.getByRole("button",{name:"ثبت واژهٔ مسدود"}).click();
  await expect(page.getByText("قانون فعال شد.")).toBeVisible();
  await page.getByRole("button",{name:"غیرفعال‌کردن عبارت آزمایشی"}).click();
  await page.getByLabel("دلیل تغییر").fill("دلیل لغو آزمایشی");
  await page.getByRole("button",{name:"تأیید تغییر قانون"}).click();
  await expect(page.getByText("قانون غیرفعال شد.")).toBeVisible();
  const writes=calls.filter(r=>r.method==="POST"&&r.path.endsWith("/reviews/blocklist"));
  expect(writes.map(r=>r.version)).toEqual(['"1"','"1"','"2"']);
  expect(writes.every(r=>Boolean(r.key))).toBe(true);
  expect(writes.at(-1)?.body).toMatchObject({id:"rule-fixture",enabled:false,reason:"دلیل لغو آزمایشی"});
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
});
