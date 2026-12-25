import { expect,test,type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';
import type { Realm } from '../lib/api/client';
import type { NotificationPreferences,NotificationPreferencesPatch } from '../lib/api/contract';
const initial=():NotificationPreferences=>({schema_version:1,version:1,push:{appointments:true,consultations:true,reviews:true,reminders:false,subscriptions:false,digest:false},quiet_hours:{enabled:false,start:'22:00',end:'08:00',timezone:'Asia/Tehran'},dispatch_enforced:false});
async function fixture(page:Page){
 await premiumFixture(page);
 const state={customer:initial(),provider:initial()};
 const gets:Realm[]=[], patches:{realm:Realm;version:string|undefined;body:NotificationPreferencesPatch}[]=[],devices:string[]=[];
 let behavior:'normal'|'conflict'|'unknown'|'malformed'|'customer-subscriptions'='normal';
 await page.route(/\/v1\/(customer|provider)\/notification-devices$/,route=>{devices.push(route.request().url());return route.fulfill({json:{devices:[],remote_enabled:false,mock_enabled:false}})});
 await page.route(/\/v1\/(customer|provider)\/notification-preferences$/,async route=>{
  const realm=new URL(route.request().url()).pathname.split('/')[2] as Realm;
  if(route.request().method()==='GET'){gets.push(realm);if(behavior==='malformed'){behavior='normal';return route.fulfill({json:{...state[realm],dispatch_enforced:true}})}if(behavior==='customer-subscriptions'){behavior='normal';return route.fulfill({json:{...state[realm],push:{...state[realm].push,subscriptions:true}}})}return route.fulfill({json:state[realm],headers:{etag:`"${state[realm].version}"`}})}
  expect(route.request().method()).toBe('PATCH');
  const version=route.request().headers()['if-match'],body=route.request().postDataJSON() as NotificationPreferencesPatch;
  patches.push({realm,version,body});expect(version).toBe(`"${state[realm].version}"`);
  if(realm==='customer'&&(body.push?.subscriptions??state[realm].push.subscriptions))return route.fulfill({status:400,json:{code:'notification.invalid_preferences',message:'synthetic invalid customer preference',request_id:'fixture'}});
  if(behavior==='conflict'){
   behavior='normal';state[realm]={...state[realm],version:state[realm].version+1,push:{...state[realm].push,reviews:false}};
   return route.fulfill({status:412,json:{code:'notification.preferences_version_conflict',message:'synthetic conflict',request_id:'fixture'}});
  }
  state[realm]={...state[realm],version:state[realm].version+1,push:{...state[realm].push,...body.push},quiet_hours:{...state[realm].quiet_hours,...body.quiet_hours}};
  if(behavior==='unknown'){behavior='normal';return route.abort('failed')}
  return route.fulfill({json:state[realm],headers:{etag:`"${state[realm].version}"`}});
 });
 return {state,gets,patches,devices,behavior:(value:typeof behavior)=>{behavior=value}};
}
const open=async(page:Page,realm:Realm)=>{await page.goto(realm==='provider'?'/provider/services/':'/account/');await page.getByRole('button',{name:'اعلان‌ها',exact:true}).click();await expect(page.getByRole('dialog')).toBeVisible()};
const activate=async(page:Page)=>{await page.getByRole('button',{name:'تنظیم ترجیحات حساب'}).click();await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toBeVisible()};
for(const realm of ['customer','provider'] as const)test(`${realm} preference read is explicit, change requires save, exact realm/CAS patch; no device registration`,async({page})=>{
 await page.setViewportSize({width:320,height:720});const f=await fixture(page);await open(page,realm);
 await expect(page.getByRole('button',{name:'تنظیم ترجیحات حساب'})).toBeVisible();expect(f.gets).toEqual([]);expect(f.patches).toEqual([]);
 await activate(page);expect(f.gets).toEqual([realm]);
 await expect(page.getByText('اعمال ترجیحات هنوز کامل نیست.',{exact:false})).toBeVisible();
 await expect(page.getByText(realm==='provider'?'شروع انجام نوبت، نظر تازه و پاسخ به نظر':'شروع انجام نوبت، پایان انجام نوبت و پاسخ به نظر',{exact:false})).toBeVisible();
 await expect(page.getByText(realm==='provider'?'پایان انجام نوبت':'نظر تازه و پاسخ به نظر',{exact:false})).toHaveCount(0);
 await expect(page.getByText('سایر گزینه‌ها فعلاً فقط ذخیره می‌شوند.',{exact:false})).toBeVisible();
 await expect(page.getByText('پیام‌های ضروری و امنیتی، پیامک و صندوق اعلان‌ها تغییر نمی‌کنند.',{exact:false})).toBeVisible();
 const save=page.getByRole('button',{name:'ذخیرهٔ ترجیحات حساب'}),appointments=page.getByRole('checkbox',{name:'نوبت‌ها',exact:true});
 await expect(save).toBeDisabled();await expect(appointments).toBeChecked();
 const subscriptions=page.getByRole('checkbox',{name:'اشتراک',exact:true});
 if(realm==='provider')await expect(subscriptions).not.toBeChecked();else await expect(subscriptions).toHaveCount(0);
 await appointments.uncheck();expect(f.patches).toEqual([]); await appointments.check();await expect(save).toBeDisabled();
 await appointments.uncheck();if(realm==='provider')await subscriptions.check();await page.getByRole('checkbox',{name:'ساعات آرام',exact:true}).check();
 await page.getByLabel('از ساعت').fill('08:00');await expect(save).toBeDisabled();
 await page.getByLabel('از ساعت').fill('23:30');await expect(save).toBeEnabled();expect(f.patches).toEqual([]);
 await save.click();await expect(page.getByText('ترجیحات حساب ذخیره شد. اعمال آن‌ها هنوز کامل نیست.')).toBeVisible();
 expect(f.patches).toEqual([{realm,version:'"1"',body:{push:{appointments:false,...(realm==='provider'?{subscriptions:true}:{})},quiet_hours:{enabled:true,start:'23:30'}}}]);
 await expect(save).toBeDisabled();expect(f.devices).toEqual([]);expect(f.state[realm].version).toBe(2);
 const dialog=page.getByRole('dialog');expect(await dialog.evaluate(el=>el.scrollWidth<=el.clientWidth+1)).toBe(true);
 await page.keyboard.press('Escape');await expect(dialog).not.toBeVisible();
});
test('stale version conflict refresh never silently retries/overwrites and requires another save',async({page})=>{
 const f=await fixture(page);await open(page,'customer');await activate(page);f.behavior('conflict');
 const appointment=page.getByRole('checkbox',{name:'نوبت‌ها',exact:true}),save=page.getByRole('button',{name:'ذخیرهٔ ترجیحات حساب'});
 await appointment.uncheck();await save.click();
 await expect(page.getByText('تنظیمات در جای دیگری تغییر کرده است.',{exact:false})).toBeVisible();
 await expect(appointment).toBeChecked();await expect(page.getByRole('checkbox',{name:'نظرها و بازخوردها'})).not.toBeChecked();await expect(save).toBeDisabled();
 expect(f.gets).toEqual(['customer','customer']);expect(f.patches).toHaveLength(1);
 await appointment.uncheck();await save.click(); await expect(page.getByText('ترجیحات حساب ذخیره شد. اعمال آن‌ها هنوز کامل نیست.')).toBeVisible();
 expect(f.patches[1]).toEqual({realm:'customer',version:'"2"',body:{push:{appointments:false}}});expect(f.state.customer.push.reviews).toBe(false);
});
test('ambiguous PATCH result is read back without replay or claiming delivery enforcement',async({page})=>{
 const f=await fixture(page);await open(page,'provider');await activate(page);f.behavior('unknown');
 const review=page.getByRole('checkbox',{name:'نظرها و بازخوردها'}),save=page.getByRole('button',{name:'ذخیرهٔ ترجیحات حساب'});
 await review.uncheck();await save.click();await expect(page.getByText('نتیجهٔ ذخیره تأیید نشد.',{exact:false})).toBeVisible();
 await expect(review).not.toBeChecked();await expect(save).toBeDisabled(); expect(f.gets).toEqual(['provider','provider']);expect(f.patches).toHaveLength(1);
});
test('same-profile session cookie change cannot submit previous draft',async({page})=>{
 const f=await fixture(page);await open(page,'customer');await activate(page);await page.getByRole('checkbox',{name:'نوبت‌ها',exact:true}).uncheck();
 const save=page.getByRole('button',{name:'ذخیرهٔ ترجیحات حساب'});await expect(save).toBeEnabled();
 await save.evaluate(button=>{document.cookie='customer_csrf=fixture-replaced; path=/';(button as HTMLButtonElement).click()});
 await page.waitForTimeout(500);expect(f.patches).toEqual([]);
});

test('account preference and device settings mount independently even through shared lazy entry',async({page})=>{
 const f=await fixture(page);await open(page,'provider');await activate(page);expect(f.devices).toEqual([]);
 await page.getByRole('button',{name:'افزودن دستگاه'}).click();await expect.poll(()=>f.devices.length).toBe(1);
 await expect(page.getByRole('heading',{name:'اعلان این دستگاه'})).toBeVisible();
 await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toBeChecked();
 expect(f.gets).toEqual(['provider']);expect(f.patches).toEqual([]);
});
test('unsupported preference response fails closed and explicit reload restores editable state',async({page})=>{
 const f=await fixture(page);f.behavior('malformed');await open(page,'customer');
 await page.getByRole('button',{name:'تنظیم ترجیحات حساب'}).click();
 await expect(page.getByText('دریافت یا تأیید تنظیمات ممکن نشد.',{exact:false})).toBeVisible();
 await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toHaveCount(0);expect(f.patches).toEqual([]);
 await page.getByRole('button',{name:'بررسی دوبارهٔ ترجیحات حساب'}).click();
 await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toBeChecked();
 expect(f.gets).toEqual(['customer','customer']);expect(f.patches).toEqual([]);
});

test('customer subscription cannot be enabled: backend-faithful 400 + invalid snapshot fails closed',async({page})=>{
 const f=await fixture(page);await open(page,'customer');
 // The local intercepted endpoint reproduces the backend realm constraint,
 // without any real account request or successful mutation.
 const rejected=await page.evaluate(async()=>{
  const response=await fetch('/v1/customer/notification-preferences',{method:'PATCH',headers:{'Content-Type':'application/json','If-Match':'"1"'},body:JSON.stringify({push:{subscriptions:true}})});
  return {status:response.status,code:(await response.json()).code};
 });
 expect(rejected).toEqual({status:400,code:'notification.invalid_preferences'});expect(f.state.customer).toEqual(initial());
 f.behavior('customer-subscriptions');await page.getByRole('button',{name:'تنظیم ترجیحات حساب'}).click();
 await expect(page.getByText('دریافت یا تأیید تنظیمات ممکن نشد.',{exact:false})).toBeVisible();
 await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toHaveCount(0);
 await page.getByRole('button',{name:'بررسی دوبارهٔ ترجیحات حساب'}).click();
 await expect(page.getByRole('checkbox',{name:'نوبت‌ها',exact:true})).toBeChecked();
 await expect(page.getByRole('checkbox',{name:'اشتراک',exact:true})).toHaveCount(0);
 await page.getByRole('checkbox',{name:'نوبت‌ها',exact:true}).uncheck();await page.getByRole('button',{name:'ذخیرهٔ ترجیحات حساب'}).click();
 await expect(page.getByText('ترجیحات حساب ذخیره شد. اعمال آن‌ها هنوز کامل نیست.')).toBeVisible();
 expect(f.patches).toEqual([{realm:'customer',version:'"1"',body:{push:{subscriptions:true}}},{realm:'customer',version:'"1"',body:{push:{appointments:false}}}]);
 expect(f.state.customer.push.subscriptions).toBe(false);
});
