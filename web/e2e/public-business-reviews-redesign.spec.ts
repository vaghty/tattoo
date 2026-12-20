import { expect, test } from "@playwright/test";
import { premiumFixture } from "./helpers/premium-fixture";

const fixed = { id:"cmt_test", comment:"نظر آزمایشی", verified_booking:false,
  created_at:"2026-11-22T09:00:00Z", updated_at:"2026-11-22T09:00:00Z", version:1, state:"active" };

test("mobile customer can post multiple comments without rating, repair rejected text and reply", async ({ page }) => {
  await premiumFixture(page);
  await page.setViewportSize({ width:320, height:800 });
  let items: (typeof fixed & {mine:boolean})[]=[];
  let reads=0, failed=false;
  await page.route(/\/v1\/public\/businesses\/arad\/reviews\?/,route=>route.fulfill({json:{items:[],count:0,average:0,next_cursor:""}}));
  await page.route(/\/v1\/(public|customer)\/businesses\/arad\/comments(?:\?.*)?$/,async route=>{
    if(route.request().method()==="GET"){
      reads++;return route.fulfill({json:{items,count:items.length,next_cursor:""}});
    }
    expect(route.request().method()).toBe("POST");
    expect(route.request().headers()["idempotency-key"]).toBeTruthy();
    const input=route.request().postDataJSON();
    expect(Object.keys(input)).toEqual(["comment"]);
    if(!failed){
      failed=true;
      return route.fulfill({status:400,json:{code:"reviews.comment_blocked",message:"متن نظر قابل انتشار نیست. لطفاً آن را بازبینی کن."}});
    }
    const added={...fixed,id:"cmt_"+(items.length+1),comment:input.comment,mine:true};
    items.unshift(added);return route.fulfill({json:{id:added.id,version:added.version}});
  });
  const reply={id:"rpl_first",role:"provider",comment:"پاسخ رسمی",state:"active",created_at:fixed.created_at,updated_at:fixed.updated_at};
  let replies:unknown[]=[reply];
  const keys:string[]=[];
  let lag=false;
  await page.route(/\/v1\/customer\/businesses\/arad\/comments\/cmt_1\/replies(?:\?.*)?$/,async route=>{
    if(route.request().method()==="GET"){
      const items=lag?[reply]:replies;
      lag=false;
      return route.fulfill({json:{items,count:items.length,next_cursor:""}});
    }
    keys.push(route.request().headers()["idempotency-key"]);
    expect(route.request().postDataJSON()).toEqual({comment:"پاسخ من",reply_to_id:reply.id});
    const newReply={...reply,id:"rpl_second",role:"customer",comment:"پاسخ من",mine:true,version:1,reply_to_id:reply.id,reply_to_role:"provider"};
    if(keys.length===1){
      replies=[newReply,...replies];
      return route.abort("connectionreset");
    }
    lag=true;
    return route.fulfill({json:{id:newReply.id,version:1}});
  });

  await page.goto("/business/@arad");
  const tab=page.getByRole("tab",{name:"نظرها"});
  await expect(tab).toBeVisible();
  expect(reads).toBe(0);
  await tab.click();
  await expect(page.getByText("هنوز کامنتی ثبت نشده است.")).toBeVisible();
  await page.getByRole("button",{name:"ثبت کامنت",exact:true}).click();
  const field=page.getByLabel("متن کامنت");
  const submit=page.getByRole("button",{name:"ارسال کامنت",exact:true});
  await field.fill("آزمون فیلتر");
  await submit.click();
  await expect(page.getByRole("tabpanel",{name:"نظرها"}).getByRole("alert")).toContainText("متن نظر قابل انتشار نیست");
  await expect(field).toHaveValue("آزمون فیلتر");
  await field.fill("<b>کامنت امن</b>");
  await submit.click();
  const first=page.getByRole("article").filter({hasText:"<b>کامنت امن</b>"});
  await expect(first).toContainText("<b>کامنت امن</b>");
  await expect(first.locator("b")).toHaveCount(0);
  await expect(page.getByText("نوبت تأییدشده")).toHaveCount(0);
  await page.getByRole("button",{name:"ثبت کامنت",exact:true}).click();
  await field.fill("کامنت جداگانه");
  await submit.click();
  await expect(page.getByText("کامنت جداگانه")).toBeVisible();
  await expect(first).toBeVisible();
  await first.getByRole("button",{name:"گفت‌وگو"}).click();
  const dialog=page.getByRole("dialog",{name:"گفت‌وگوی نظر"});
  await expect(dialog.getByText("پاسخ رسمی")).toBeVisible();
  await dialog.getByRole("button",{name:"پاسخ",exact:true}).click();
  await expect(dialog.getByLabel("متن پاسخ")).toBeFocused();
  await dialog.getByLabel("متن پاسخ").fill("پاسخ من");
  const editor = dialog.getByLabel("متن پاسخ");
  const canLeave = () => page.evaluate(() => window.dispatchEvent(new Event('beforeunload',{cancelable:true})));
  await expect.poll(canLeave).toBe(false);
  for (const action of ["escape", "retarget", "cancel"]) {
    const prompts: string[] = [];
    page.once("dialog", async prompt => {
      prompts.push(prompt.message());
      await prompt.dismiss();
    });
    if (action === "escape") await page.keyboard.press("Escape");
    else await dialog.getByRole("button",{name:action === "cancel" ? "انصراف" : "پاسخ",exact:true}).click();
    expect(prompts).toEqual(["پاسخ ارسال نشده است. متن را کنار می‌گذاری؟"]);
    await expect(editor).toHaveValue("پاسخ من");
  }
  await dialog.getByRole("button",{name:"ارسال پاسخ",exact:true}).click();
  await expect(editor).toBeDisabled();
  await expect(editor).toHaveValue("پاسخ من");
  await dialog.getByRole("button",{name:"بررسی وضعیت"}).click();
  const refresh=dialog.getByRole("button",{name:"تازه‌سازی پاسخ‌ها"});
  await expect(refresh).toBeVisible();
  expect(keys[0]).toBeTruthy();
  expect(keys).toEqual([keys[0],keys[0]]);
  await refresh.click();
  await expect(dialog.getByText("در پاسخ به کسب‌وکار")).toBeVisible();
  await expect(dialog.getByRole("status").filter({hasText:"پاسخت ثبت شد."})).toHaveCount(1);
  expect(keys).toHaveLength(2);
  await expect(dialog.getByText("پاسخ من",{exact:true})).toBeVisible();
  await expect.poll(canLeave).toBe(true);
  await editor.fill("حذف پیش‌نویس");
  page.once("dialog", prompt => prompt.accept());
  await page.keyboard.press("Escape");
  await first.getByRole("button",{name:"گفت‌وگو"}).click();
  await expect(dialog.getByLabel("متن پاسخ")).toHaveValue("");
  await page.keyboard.press("Escape");
  await expect(first.getByRole("button",{name:"گفت‌وگو"})).toBeFocused();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
});

test("business owner hides a comment with reason and version, removing its conversation entry", async ({page})=>{
  await premiumFixture(page);
  await page.setViewportSize({width:390,height:844});
  let hidden=false;
  await page.route(/\/v1\/provider\/comments\?/,route=>route.fulfill({json:{
    items:hidden?[]:[{...fixed,verified_booking:true}],count:hidden?0:1,next_cursor:"",
  }}));
  await page.route("**/v1/provider/comments/cmt_test/hide",route=>{
    expect(route.request().headers()["if-match"]).toBe('"1"');
    expect(route.request().headers()["idempotency-key"]).toBeTruthy();
    expect(route.request().postDataJSON()).toEqual({reason:"دلیل آزمون ثبت‌شده"});
    hidden=true;return route.fulfill({json:{id:fixed.id,version:2}});
  });
  await page.goto("/provider/profile/");
  await page.getByRole("button",{name:"مدیریت نظرها",exact:true}).click();
  const panel=page.getByRole("dialog");
  await expect(panel.getByText("نوبت تأییدشده")).toBeVisible();
  await expect(panel.getByRole("button",{name:"گفت‌وگو"})).toBeVisible();
  await panel.getByRole("button",{name:"پنهان‌کردن کامنت",exact:true}).click();
  await panel.getByLabel("دلیل پنهان‌کردن کامنت").fill("دلیل آزمون ثبت‌شده");
  await panel.getByRole("button",{name:"تأیید پنهان‌کردن کامنت",exact:true}).click();
  await expect(panel.getByText("هنوز کامنتی ثبت نشده است.")).toBeVisible();
  await expect(panel.getByRole("button",{name:"گفت‌وگو"})).toHaveCount(0);
  await expect(panel.getByText("نظر آزمایشی")).toHaveCount(0);
});

test("notice reply survives rejection, then clears on customer identity change",async({page})=>{
  await premiumFixture(page);
  let actor="reader-a";
  const writes:string[]=[];
  await page.route("**/v1/customer/profile",route=>route.fulfill({json:{
    id:actor, realm:"customer", name:"خواننده", version:1, csrf_token:"fixture", memberships:[], test_mode:true
  }}));
  await page.route(/\/v1\/(public|customer)\/businesses\/arad\/comments(?:\?.*)?$/,route=>
    route.fulfill({json:{items:[fixed],count:1,next_cursor:""}}));
  await page.route(/\/v1\/(public|customer)\/businesses\/arad\/comments\/cmt_test\/replies(?:\?.*)?$/,route=>{
    if(route.request().method()==="GET")return route.fulfill({json:{items:[],count:0,next_cursor:""}});
    writes.push(actor);
    return route.fulfill({status:400,json:{code:"reviews.comment_blocked",message:"متن پاسخ را بازبینی کن.",request_id:"fixture"}});
  });
  await page.goto("/business/@arad?review=cmt_test");
  const dialog=page.getByRole("dialog",{name:"گفت‌وگوی نظر"});
  const editor=dialog.getByLabel("متن پاسخ");
  const privateText="پرسش پیش‌نویس خواننده";
  await editor.fill(privateText);
  await dialog.getByRole("button",{name:"ارسال پاسخ"}).click();
  await expect(dialog.getByRole("alert")).toBeVisible();
  await expect(editor).toHaveValue(privateText);
  await page.evaluate(()=>window.dispatchEvent(new CustomEvent("barbers-session",{detail:{realm:"provider"}})));
  await expect(editor).toHaveValue(privateText);
  actor="reader-b";
  const next=page.waitForResponse("**/v1/customer/profile");
  await page.evaluate(()=>window.dispatchEvent(new CustomEvent("barbers-session",{detail:{realm:"customer"}})));
  await next;
  await expect(editor).toHaveValue("");
  await expect(dialog.getByRole("alert")).toHaveCount(0);
  expect(await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage]))).not.toContain(privateText);
  await editor.fill("سؤال مشتری دوم");
  await page.route(/\/v1\/provider\/comments\?/,route=>route.fulfill({json:{
    items:[fixed],count:1,next_cursor:"",
  }}));
  await page.route("**/v1/provider/comments/cmt_test/replies?*",route=>route.fulfill({json:{items:[],count:0,next_cursor:""}}));
  await page.goto("/provider/profile/");
  await page.getByRole("button",{name:"مدیریت نظرها",exact:true}).click();
  await page.getByRole("button",{name:"گفت‌وگو",exact:true}).click();
  await expect(page.getByRole("dialog",{name:"گفت‌وگوی نظر"}).getByLabel("متن پاسخ")).toHaveValue("");
  expect(writes).toEqual(["reader-a"]);
});
