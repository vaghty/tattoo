import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import { today } from '../lib/format';
import { persianDate, shiftDate } from '../lib/persian-date';

type Write = { body: unknown; key: string };
const date = shiftDate(today(), 2);
const customer = { id: 'fixture-client', name: 'مشتری آزمایشی', phone: '+989123456789', version: 1, archived: false };
const workspace = { id: 'fixture-business', username: 'test-barbers', version: 1, published: true, document: {
 name: 'آرایشگاه آزمایشی', owner_name: 'آراد', address: 'نشانی آزمایشی', neighborhood: 'تهران',
 services: [{ id: 'svc-fixture', name: 'کوتاهی مو', duration_minutes: 30, price_rial: '3000000', deposit_percent: 0, archived: false }],
 week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '08:00', end: '20:00' }] })), exceptions: [],
} };
async function fixture(page:Page) {
 const writes: Write[] = [], reads: string[] = [], failedDates = new Set<string>();
 const root = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out');
 if (process.env.PLAYWRIGHT_EXPORT === '1') await page.route('**/*',async route=>{
  const path = new URL(route.request().url()).pathname;
  if (path.startsWith('/v1/')) return route.fallback();
  const file = resolve(root,'.' + path + (path.endsWith('/') ? 'index.html' : ''));
  if (!file.startsWith(root+'/')) return route.abort();
  const types: Record<string,string> = {'.html':'text/html','.css':'text/css','.js':'text/javascript','.woff2':'font/woff2','.svg':'image/svg+xml'};
  try { return await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); } catch { return route.fulfill({status:404}); }
 });
 await page.route('**/v1/**',async route=>{
  const req = route.request(), url = new URL(req.url()), path = url.pathname;
  if(path.endsWith('/notifications/stream')) return route.abort();
  if(req.method() === 'POST' && path.endsWith('/provider/appointments')) {
   writes.push({ body:req.postDataJSON(), key:req.headers()['idempotency-key'] });
   if(writes.length===1)return route.fulfill({status:409,json:{code:'shop.schedule_conflict',message:'Request rejected'}});
   if(writes.length===2)return route.abort('failed');
   return route.fulfill({json:{id:'fixture-appointment'}});
  }
  if(path.endsWith('/profile'))return route.fulfill({json:{id:'fixture-provider',realm:'provider',name:'آراد',phone:'+989100000000',version:1,csrf_token:'fixture-only',memberships:[],test_mode:true}});
  if(path.endsWith('/workspace'))return route.fulfill({json:workspace});
  if(path.endsWith('/clients'))return route.fulfill({json:{items:[customer],next_cursor:''}});
  if(path.endsWith('/calendar/range')) {
   const from = url.searchParams.get('from')!, to = url.searchParams.get('to')!;
   reads.push(from);
   if(failedDates.has(from))return route.fulfill({status:503,headers:{'X-Request-ID':'fixture-read-503'},json:{code:'request.failed',message:'private example stack trace'}});
   const days=[];
   for(let d=from;d<=to;d=shiftDate(d,1))days.push({date:d,spans:[{state:'free',start:'08:00',end:'20:00'}],appointments:[]});
   return route.fulfill({json:{days}});
  }
  return route.fulfill({json:{items:[],next_cursor:'',unread_count:0}});
 });
 return {writes,reads,failedDates};
}
async function typeTime(page:Page,value:string) {
 await page.getByRole('button',{name:'ساعت شروع',exact:true}).click();
 await page.getByRole('button',{name:'ورود مستقیم ساعت',exact:true}).click();
 await page.getByRole('textbox',{name:'ورود مستقیم ساعت'}).fill(value);
 await page.getByRole('button',{name:'تأیید ساعت',exact:true}).click();
}

test('opening the date selector needs no calendar API; repeated openings use its loaded module', async({page})=>{
 await page.setViewportSize({width:320,height:580});
 const f=await fixture(page);await page.goto('/provider/calendar/?date='+date);
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',date);
 const trigger=page.getByRole('button',{name:'انتخاب تاریخ تقویم',exact:true});
 const start=f.reads.length;
 await trigger.click();
 const calendar=page.getByRole('dialog',{name:'انتخاب تاریخ تقویم',exact:true});
 await expect(calendar.getByRole('grid')).toBeVisible();
 await expect(calendar.locator('[data-date="'+date+'"]')).toBeFocused();
 await calendar.locator('[data-date="'+date+'"]').press('ArrowLeft');
 await expect(calendar.locator('[data-date="'+shiftDate(date,1)+'"]')).toBeFocused();
 await expect(calendar.getByRole('combobox',{name:'ماه تقویم'})).toBeVisible();
 await page.keyboard.press('Escape');
 await expect(calendar).toHaveCount(0);await expect(trigger).toBeFocused();
 const requestKeys: string[] = [];
 const origin = new URL(page.url()).origin;
 page.on('request', req => {
  if(req.resourceType() !== 'script') return;
  const url = new URL(req.url());
  // The root PWA loader starts on a timer, independently of date selection.
  if(url.origin === origin && url.pathname === '/offline-runtime.js' && !url.search) return;
  requestKeys.push(req.url());
 });
 await trigger.click();
 await expect(calendar.getByRole('grid')).toBeVisible();
 await page.getByRole('heading',{name:'تقویم نوبت‌ها'}).click();
 await expect(calendar).toHaveCount(0);
 expect(f.reads.length).toBe(start);expect(requestKeys).toEqual([]);
 await trigger.click();
 const selected = shiftDate(date,1);
 if(persianDate(selected).month!==persianDate(date).month)await calendar.getByRole('button',{name:'ماه بعدی',exact:true}).click();
 await calendar.locator('[data-date="'+selected+'"]').click();
 await expect(calendar).toHaveCount(0);
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',shiftDate(date,1));
 expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBe(320);
 expect(f.writes).toHaveLength(0);
});

test('manual booking keeps draft through errors; accepts Persian time, duration and phone; rechecks only the same uncertain write',async({page})=>{
 await page.setViewportSize({width:320,height:580});
 const f=await fixture(page);await page.goto('/provider/calendar/?date='+date);
 await page.getByRole('button',{name:'نوبت دستی',exact:true}).click();
 const form=page.getByRole('dialog',{name:'نوبت دستی تازه',exact:true});
 const save=form.getByRole('button',{name:'ثبت نوبت',exact:true});
 await save.click();await expect(form.getByRole('alert')).toContainText('ساعت شروع را انتخاب کن');
 await expect(form.getByRole('button',{name:'ساعت شروع',exact:true})).toBeFocused();
 expect(f.writes).toHaveLength(0);
 await typeTime(page,'۲۳۵۹');
 await expect(form.getByText('برای این روز زمان کافی نمانده.')).toBeVisible();await expect(save).toBeDisabled();
 await typeTime(page,'۱۴۳۷');
 const duration=form.getByLabel('مدت دلخواه (دقیقه)',{exact:true});
 await duration.fill('۰۷');await expect(duration).toHaveAttribute('aria-invalid','true');await expect(save).toBeDisabled();
 await duration.fill('۴۵');await expect(form.getByText('14:37 — 15:22')).toBeVisible();
 await form.getByRole('radio',{name:'مشتری تازه'}).check();
 await form.getByLabel('نام مشتری',{exact:true}).fill('مشتری آزمایشی');
 const phone=form.getByLabel('شمارهٔ موبایل مشتری',{exact:true});
 await phone.fill('۰۹۱۲۹');await save.click();
 await expect(form.getByRole('alert')).toContainText('شمارهٔ موبایل ایران را کامل بنویس');
 await expect(phone).toBeFocused();expect(f.writes).toHaveLength(0);
 await phone.fill('۰۹۱۲۳۴۵۶۷۸۹');await save.click();
 await expect(form.getByRole('alert')).toContainText('این بازه دیگر آزاد نیست');
 await expect(phone).toHaveValue('09123456789');
 await typeTime(page,'۱۵۱۰');await save.click();
 const verify=form.getByRole('button',{name:'بررسی نتیجهٔ همان درخواست'});
 await expect(verify).toBeVisible();await expect(phone).toBeDisabled();
 await expect(form.getByRole('alert')).toContainText('نتیجهٔ درخواست مشخص نیست');
 expect(f.writes).toHaveLength(2);expect(f.writes[0].key).not.toBe(f.writes[1].key);
 await verify.click();await expect(page.getByRole('status').filter({hasText:'نوبت ثبت شد.'})).toBeVisible();
 expect(f.writes[2]).toEqual(f.writes[1]);
 expect(f.writes[2].body).toMatchObject({date,start:'15:10',end:'15:55',new_client:{name:'مشتری آزمایشی',phone:'09123456789'}});
});

test('a range read failure is localized, never shows the prior date as the next day, and can retry', async({page})=>{
 await page.setViewportSize({width:390,height:640});
 const f=await fixture(page); f.failedDates.add(shiftDate(date,1));
 await page.goto('/provider/calendar/?date='+date);
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',date);
 await page.getByRole('button',{name:'بازهٔ بعدی',exact:true}).click();
 const issue=page.getByRole('alert').filter({hasText:'fixture-read-503'});
 await expect(issue).toContainText('این بخش در دسترس نیست');
 await expect(issue).not.toContainText('private example stack trace');
 await expect(page.locator('.schedule-column')).toHaveCount(0);
 f.failedDates.delete(shiftDate(date,1));
 await issue.getByRole('button',{name:'تلاش دوباره',exact:true}).click();
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',shiftDate(date,1));
 await expect(issue).toHaveCount(0);expect(f.writes).toHaveLength(0);
});

test.describe('Android-style short viewport and touch',()=>{
 test.use({hasTouch:true,viewport:{width:320,height:580},isMobile:true});
 test('touch hour and minute, then dismiss only the nested picker, not the booking sheet',async({page})=>{
  await fixture(page);await page.goto('/provider/calendar/?date='+date);
  await page.getByRole('button',{name:'نوبت دستی',exact:true}).tap();
  const form=page.getByRole('dialog',{name:'نوبت دستی تازه',exact:true});
  await form.getByRole('button',{name:'ساعت شروع',exact:true}).tap();
  await page.getByRole('radio',{name:'ساعت 14',exact:true}).tap();
  await page.getByRole('radio',{name:'دقیقه 35',exact:true}).tap();
  await expect(form.getByRole('button',{name:'ساعت شروع',exact:true})).toContainText('14:35');
  await form.getByRole('button',{name:'تاریخ نوبت',exact:true}).tap();
  const pop=page.getByRole('dialog',{name:'تاریخ نوبت',exact:true});
  await expect(pop.getByRole('grid')).toBeVisible();
  expect(await pop.evaluate(node=>node.scrollHeight>node.clientHeight)).toBe(true);
  await page.keyboard.press('Escape');
  await expect(pop).toHaveCount(0);await expect(form).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBe(320);
 });
});
