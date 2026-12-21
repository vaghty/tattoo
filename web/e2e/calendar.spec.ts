import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import { addDays, visibleDates } from '../components/calendar/model';
import { dateLabel, today } from '../lib/format';
const date = addDays(today(), 1);
test.beforeEach(async ({ page }) => {
 // These businesses are API fixtures, not rows in the real server database.
 await page.route('**/business/@*', async route => route.fulfill({body:await readFile(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', 'business/index.html')),contentType:'text/html'}));
 if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
 await page.route('**/*', async route => {
  let path = new URL(route.request().url()).pathname;
  if (path.startsWith('/v1/')) return route.fallback();
  if (path.startsWith('/business/@')) path = '/business/';
  const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
  if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
  const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
  try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); } catch { await route.fulfill({ status: 404, body: '' }); }
 });
});
async function fixture(page: Page, uncertain = false) {
 let workspace = { id: 'biz1', username: 'arad_barber', version: 1, published: true, document: { name: 'آرایشگاه آراد', owner_name: 'آراد رحیمی', address: 'تهران، یوسف‌آباد', neighborhood: 'یوسف‌آباد', services: [{ id: 'svc1', name: 'کوتاهی مو', duration_minutes: 30, price_rial: '3000000', deposit_percent: 0, archived: false }], week: Array.from({ length: 7 }, (_, day) => ({ day, intervals: [{ start: '09:00', end: '18:00' }] })), exceptions: [] as any[] } };
 let appointment: any = { id: 'apt1', client_id: 'cli1', client_name: 'علی رضایی', service_id: 'svc1', service_name: 'کوتاهی مو', price_rial: '3000000', starts_at: date + 'T10:00:00+03:30', ends_at: date + 'T11:00:00+03:30', status: 'confirmed', version: 1, services: [], payment_mode: 'manual' };
 const writes: { path: string; body: any; key: string }[] = [];
 await page.route('**/v1/**', async route => {
  const request = route.request(), url = new URL(request.url()), path = url.pathname;
  const send = (json: any, status = 200) => route.fulfill({ json, status });
  if (request.method() !== 'GET' && !path.endsWith('/view')) {
   const body = request.postData() ? request.postDataJSON() : null; writes.push({ path, body, key: request.headers()['idempotency-key'] });
   if (path.endsWith('/workspace')) { workspace = { ...workspace, ...body, version: workspace.version + 1 }; return send(workspace); }
   if (path.endsWith('/cancel')) { appointment = null; return send({ id: 'apt1' }); }
   if (path.endsWith('/time')) { const end=new Date(Date.parse(body.date+'T'+body.start+':00+03:30')+Date.parse(appointment.ends_at)-Date.parse(appointment.starts_at)).toLocaleTimeString('en-GB',{timeZone:'Asia/Tehran',hour:'2-digit',minute:'2-digit'}); appointment = { ...appointment, starts_at: body.date + 'T' + body.start + ':00+03:30', ends_at:body.date+'T'+end+':00+03:30' }; return send({ id: 'apt1' }); }
   if (path.endsWith('/appointments')) { if (uncertain && writes.filter(w => w.path.endsWith('/appointments')).length === 1) return route.abort('failed'); return send({ id: 'apt2' }); }
  }
  if (path.endsWith('/notifications/stream')) return route.abort();
  if (path.endsWith('/profile')) return send({ id: 'provider1', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true });
  if (path.endsWith('/workspace') || path === '/v1/public/businesses/arad_barber') return send(workspace);
  if (path.endsWith('/clients')) return send({ items: [{ id: 'cli1', name: 'علی رضایی', phone: '+989120000000', version: 1, archived: false }], next_cursor: '' });
  if (path.endsWith('/availability'))return send({slots:[{start:'09:00',end:'09:30'}],duration_minutes:30,date:url.searchParams.get('date')});
  if (path.endsWith('/calendar/range') || path.endsWith('/calendar')) {
   const from = url.searchParams.get('from')!, to = url.searchParams.get('to')!, days = [];
   for (let d = from; d <= to; d = addDays(d, 1)) days.push({ date: d, spans: [{ start: '00:00', end: '09:00', state: 'closed' }, { start: '09:00', end: '10:00', state: 'free' }, { start: '10:00', end: '11:00', state: appointment ? 'booked' : 'free' }, { start: '11:00', end: '12:00', state: 'free' }, { start: '12:00', end: '12:30', state: 'locked' }, { start: '12:30', end: '18:00', state: 'free' }, { start: '18:00', end: '24:00', state: 'closed' }], ...(path.includes('/provider/') && appointment ? { appointments: [{ ...appointment, starts_at: d + appointment.starts_at.slice(10), ends_at: d + appointment.ends_at.slice(10) }] } : {}) });
   return send({ days });
  }
  if (path.endsWith('/view')) return route.fulfill({ status: 204 });
  if (path.endsWith('/content')) return send({ items: [], avatar_media_id: '', version: 1 });
  return send({ items: [], next_cursor: '', unread_count: 0 });
 });
 return writes;
}
async function freeSelection(page: Page) { const button = page.locator('button.schedule-span.free').first(); await button.focus(); await button.press('Enter'); }
async function setTime(page:Page,label:string,hour:string,minute:string){await page.getByRole('button',{name:label,exact:true}).click();await page.getByRole('radio',{name:'ساعت '+hour,exact:true}).click();await page.getByRole('radio',{name:'دقیقه '+minute,exact:true}).click()}
for (const width of [320, 390, 1280]) test(`calendar day week month and inline client at ${width}px`, async ({ page }, info) => {
 await page.setViewportSize({ width, height: 900 }); const writes = await fixture(page); await page.goto('/provider/calendar/?date=' + date);
 await expect(page.locator('.schedule-appointment')).toHaveCount(1);
 for (const state of ['free', 'closed', 'locked', 'booked']) await expect(page.locator('.schedule-key.' + state)).toBeVisible();
 await expect(page.locator('.provider-shell-calendar')).toBeVisible();
 const geometry = await page.evaluate(() => {
  const grid = document.querySelector('.schedule-scroll')!.getBoundingClientRect();
  const main = document.querySelector('.provider-main')!.getBoundingClientRect();
  return { pageHeight: document.documentElement.scrollHeight, viewport: innerHeight, gridHeight: grid.height, gridWidth: grid.width, mainWidth: main.width };
 });
 expect(geometry.pageHeight).toBeLessThanOrEqual(geometry.viewport + 1);
 expect(geometry.gridHeight).toBeGreaterThan(geometry.viewport * .45);
 expect(geometry.gridWidth).toBeGreaterThanOrEqual(geometry.mainWidth - 1);
 await page.screenshot({ path: info.outputPath(`calendar-day-${width}.png`), fullPage: true });
 await page.getByRole('button', { name: 'هفته', exact: true }).click(); await expect(page.locator('.schedule-column')).toHaveCount(width <= 760 ? 1 : 7);
 if (width <= 760) {
  const days = page.getByRole('group', {name:'روزهای هفته'}).getByRole('button');
  await expect(days).toHaveCount(7);
  for (const day of await days.all()) await expect(day).toBeInViewport();
  const target = days.nth(1);
  await target.click();
  await expect(target).toHaveAttribute('aria-pressed','true');
  await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',visibleDates(date,'week')[1]);
  await target.press('ArrowLeft');
  await expect(days.nth(2)).toBeFocused();
  await expect(days.nth(2)).toHaveAttribute('aria-pressed','true');
  await expect(page.getByRole('button',{name:'هفته',exact:true})).toHaveAttribute('aria-pressed','true');
  expect(await page.locator('.schedule-scroll').evaluate(el=>el.scrollWidth <= el.clientWidth + 1)).toBe(true);
  await page.getByRole('button',{name:'بازهٔ بعدی',exact:true}).click();
  await expect(days.nth(2)).toHaveAttribute('aria-pressed','true');
  await page.getByRole('button',{name:'بازهٔ قبلی',exact:true}).click();
  await days.nth(visibleDates(date,'week').indexOf(date)).click();
 } else {
  await expect(page.getByRole('group',{name:'روزهای هفته'})).toHaveCount(0);
 }
 await expect.poll(() => page.locator('.schedule-scroll').evaluate(el => el.scrollTop)).toBeGreaterThan(0);
 expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false);
 await page.screenshot({ path: info.outputPath(`calendar-week-${width}.png`), fullPage: true });
 await page.getByRole('button', { name: 'ماه', exact: true }).click(); await expect(page.locator('.schedule-month-day').first()).toBeVisible();
 await page.screenshot({ path: info.outputPath(`calendar-month-${width}.png`), fullPage: true });
 await page.getByRole('button', { name: 'روز', exact: true }).click(); await freeSelection(page);
 await page.getByRole('button', { name: 'ثبت نوبت', exact: true }).click(); await page.getByRole('radio', { name: 'مشتری تازه' }).check();
 await page.getByLabel('نام مشتری', { exact: true }).fill('مشتری حضوری'); await page.getByLabel('شمارهٔ موبایل مشتری').fill('09123334455');
 await page.getByRole('button', { name: 'ثبت نوبت', exact: true }).click(); await expect(page.getByRole('status').filter({ hasText: 'نوبت ثبت شد.' })).toBeVisible();
 expect(writes[0].body).toMatchObject({ date, start: '09:00', end: '09:30', new_client: { name: 'مشتری حضوری', phone: '09123334455' } });
});
test('weekly layout adapts when a narrow provider viewport widens',async({page})=>{
 await page.setViewportSize({width:390,height:844}); const writes=await fixture(page);await page.goto('/provider/calendar/?date='+date);
 const week=page.getByRole('button',{name:'هفته',exact:true});
 await week.click();
 const strip=page.getByRole('group',{name:'روزهای هفته'});
 await expect(strip.getByRole('button')).toHaveCount(7);
 await strip.getByRole('button').last().click();
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',visibleDates(date,'week')[6]);
 await page.setViewportSize({width:1280,height:900});
 await expect(strip).toHaveCount(0);
 await expect(page.locator('.schedule-column')).toHaveCount(7);
 await page.setViewportSize({width:390,height:844});
 await expect(strip.getByRole('button').last()).toHaveAttribute('aria-pressed','true');
 await expect(page.locator('.schedule-column')).toHaveAttribute('data-date',visibleDates(date,'week')[6]);
 await expect(week).toHaveAttribute('aria-pressed','true');
 expect(writes).toHaveLength(0);
});

test('provider closes selected range and manages appointment with keyboard', async ({ page }) => {
 const writes = await fixture(page); await page.goto('/provider/calendar/?date=' + date); await freeSelection(page);
 await page.getByRole('button', { name: 'بستن بازه' }).click(); await page.getByRole('button', { name: 'تأیید بستن بازه' }).click();
 await expect(page.getByRole('status').filter({ hasText: 'این بازه برای رزرو بسته شد.' })).toBeVisible();
 expect(writes[0].body.document.exceptions).toEqual([{ date, intervals: [{ start: '09:30', end: '18:00' }] }]);
 await page.locator('.schedule-appointment').click(); await expect(page.getByRole('dialog')).toContainText('علی رضایی');
 await page.getByRole('button', { name: 'جابجایی', exact: true }).click(); await setTime(page, 'ساعت شروع', '14', '00'); await page.getByRole('button', { name: 'ذخیرهٔ زمان تازه' }).click();
 expect(writes.at(-1)?.body).toEqual({ date, start: '14:00' });
 await page.locator('.schedule-appointment').click(); await page.getByRole('button', { name: 'لغو نوبت', exact: true }).click(); await page.getByRole('button', { name: 'تأیید لغو نوبت' }).click(); await expect(page.locator('.schedule-appointment')).toHaveCount(0);
});
test('drag selection and unknown booking preserve the exact request', async ({ page }) => {
 const writes = await fixture(page, true); await page.goto('/provider/calendar/?date=' + date);
 const free = page.locator('button.schedule-span.free').first(); await free.scrollIntoViewIfNeeded(); const rect = (await free.boundingBox())!;
 await page.mouse.move(rect.x + rect.width / 2, rect.y + 6); await page.mouse.down(); await page.mouse.move(rect.x + rect.width / 2, rect.y + 41, { steps: 8 }); await page.mouse.up();
 await expect(page.getByRole('dialog')).toContainText('09:05 — 09:45');
 await page.getByRole('button', { name: 'ثبت نوبت', exact: true }).click(); await page.getByRole('combobox', { name: 'مشتری', exact: true }).selectOption('cli1'); await page.getByRole('button', { name: 'ثبت نوبت', exact: true }).click();
 await page.getByRole('button', { name: 'بررسی نتیجهٔ همان درخواست' }).click(); await expect(page.getByRole('status').filter({ hasText: 'نوبت ثبت شد.' })).toBeVisible();
 expect(writes).toHaveLength(2); expect(writes[0]).toEqual(writes[1]);
});
test('public profile shows anonymous calendar and passes time into booking', async ({ page }) => {
 await page.setViewportSize({ width: 390, height: 844 }); await fixture(page); await page.goto('/business/@arad_barber');
 await expect(page.locator('.public-availability')).toHaveCount(0);
 await page.getByRole('tab', { name: 'وقت‌های آزاد', exact: true }).click();
 await expect(page.getByRole('heading', { name: 'کدام وقت برایت بهتر است؟' })).toBeVisible();
 const availability = page.locator('.public-availability');
 await availability.getByRole('checkbox', { name: /کوتاهی مو/ }).check();
 await availability.getByRole('button', { name: dateLabel(date), exact: true }).click();
 await expect(availability).not.toContainText('علی رضایی');
 const slot = availability.getByRole('button', { name: '09:00', exact: true });
 await slot.click();
 let finishCheck!: () => void;
 const pendingCheck = new Promise<void>(resolve => { finishCheck = resolve; });
 await page.route(url => url.pathname.endsWith('/availability') && url.searchParams.get('date') === date, async route => {
  await pendingCheck;
  await route.fallback();
 }, { times: 1 });
 try {
  await availability.getByRole('button', { name: 'ادامه رزرو' }).click();
  await expect(slot).toBeDisabled();
 } finally {
  finishCheck();
 }
 await expect(page).toHaveURL(/\/booking\/\?/);
 expect(Object.fromEntries(new URL(page.url()).searchParams)).toEqual({ business: 'arad_barber', services: 'svc1', date, start: '09:00' });
 await expect(page.getByRole('checkbox').first()).toBeChecked();
 await page.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
 await expect(page.locator('.booking-footer strong').first()).toHaveText('09:00');
});

test('accurate hover preview, duration choice, and reopening a closed range', async ({ page }, info) => {
 const writes=await fixture(page);await page.goto('/provider/calendar/?date='+date);
 const free=page.locator('button.schedule-span.free').first();await free.scrollIntoViewIfNeeded();const box=(await free.boundingBox())!;
 await page.mouse.move(box.x+box.width/2,box.y+6);
 await expect(page.locator('.schedule-preview')).toHaveAttribute('data-start','09:05');
 await expect(page.locator('.schedule-preview')).toHaveAttribute('data-end','09:35');
 await page.screenshot({path:info.outputPath('calendar-hover.png'),fullPage:true});
 await page.mouse.move(box.x+box.width/2,box.y+21);
 await expect(page.locator('.schedule-preview')).toHaveAttribute('data-start','09:20');
 await expect(page.locator('.schedule-preview')).toHaveAttribute('data-end','09:50');
 await free.focus();await free.press('ArrowDown');await free.press('Enter');
 await expect(page.getByRole('button',{name:'۳۰ دقیقه',exact:true})).toHaveAttribute('aria-pressed','true');
 await page.getByRole('button',{name:'۴۵ دقیقه',exact:true}).click();
 await expect(page.locator('.calendar-allocation')).toContainText('09:05 — 09:50');
 await page.getByRole('button',{name:'بستن بازه',exact:true}).click();await page.getByRole('button',{name:'تأیید بستن بازه'}).click();
 expect(writes[0].body.document.exceptions[0].intervals).toEqual([{start:'09:00',end:'09:05'},{start:'09:50',end:'18:00'}]);
 await expect(page.getByRole('dialog')).toHaveCount(0);
 const closed=page.locator('button.schedule-span.closed').last();await closed.focus();await closed.press('Enter');
 await expect(page.getByRole('button',{name:'۳۰ دقیقه',exact:true})).toHaveAttribute('aria-pressed','true');
 await page.getByRole('button',{name:'۶۰ دقیقه',exact:true}).click();await page.getByRole('button',{name:'بازکردن بازه',exact:true}).click();
 await page.getByRole('button',{name:'تأیید بازکردن بازه'}).click();
 await expect(page.getByRole('status').filter({hasText:'این بازه برای رزرو باز شد.'})).toBeVisible();
 expect(writes.at(-1)?.body.document.exceptions[0].intervals).toEqual([{start:'09:00',end:'09:05'},{start:'09:50',end:'19:00'}]);
});

test('drop reschedules immediately, invalid drops do not write, and live events refresh', async ({page}) => {
 await page.setViewportSize({width:1280,height:1100});const writes=await fixture(page);await page.goto('/provider/calendar/?date='+date);
 const appointment=page.locator('.schedule-appointment');await appointment.scrollIntoViewIfNeeded();
 async function dragTo(hour:number) {
  const a=(await appointment.boundingBox())!,column=(await page.locator('.schedule-column').boundingBox())!;
  await page.mouse.move(a.x+a.width/2,a.y+8);await page.mouse.down();await page.mouse.move(a.x+a.width/2,column.y+hour*60+8,{steps:12});
 }
 await dragTo(12);await expect(page.locator('.schedule-drag-preview')).toHaveClass(/invalid/);await page.mouse.up();
 expect(writes).toHaveLength(0);await expect(appointment).toHaveAttribute('aria-label',/10:00/);
 await dragTo(11);await expect(page.locator('.schedule-drag-preview')).toHaveClass(/valid/);await page.mouse.up();
 await expect(appointment).toHaveAttribute('aria-label',/11:00/);expect(writes).toHaveLength(1);
 expect(writes[0]).toMatchObject({path:'/v1/provider/appointments/apt1/time',body:{date,start:'11:00'}});
 await expect(page.getByRole('dialog')).toHaveCount(0);
 let reads=0;await page.route('**/v1/provider/calendar/range?*',async route=>{reads++;await route.fallback()});
 await page.evaluate(()=>window.dispatchEvent(new Event('barbers-notifications-refresh')));
 await expect.poll(()=>reads).toBeGreaterThan(0);
});

test('shared 24-hour clock supports both rings, minutes, and direct entry at 320px',async({page},info)=>{
 await page.setViewportSize({width:320,height:850});await fixture(page);await page.goto('/provider/calendar/?date='+date);
 await page.getByRole('button',{name:'نوبت دستی',exact:true}).click();await page.getByRole('button',{name:'ساعت شروع',exact:true}).click();
 await expect(page.locator('.clock-dial').getByRole('radio')).toHaveCount(24);
 await page.screenshot({path:info.outputPath('clock-24h-320.png'),fullPage:true,animations:'disabled'});
 await page.getByRole('radio',{name:'ساعت 23',exact:true}).click();await page.getByRole('radio',{name:'دقیقه 55',exact:true}).click();
 await expect(page.getByRole('button',{name:'ساعت شروع',exact:true})).toContainText('23:55');
 await page.getByRole('button',{name:'ساعت شروع',exact:true}).click();await page.getByRole('radio',{name:'ساعت 00',exact:true}).click();await page.getByRole('radio',{name:'دقیقه 00',exact:true}).click();
 await expect(page.getByRole('button',{name:'ساعت شروع',exact:true})).toContainText('00:00');
 await page.getByRole('button',{name:'ساعت شروع',exact:true}).click();await page.getByRole('button',{name:'ورود مستقیم ساعت',exact:true}).click();
 await page.getByRole('textbox',{name:'ورود مستقیم ساعت'}).fill('24:00');await expect(page.getByRole('button',{name:'تأیید ساعت'})).toBeDisabled();
 await page.getByRole('textbox',{name:'ورود مستقیم ساعت'}).fill('۱۴:۳۷');await page.getByRole('button',{name:'تأیید ساعت'}).click();
 await expect(page.getByRole('button',{name:'ساعت شروع',exact:true})).toContainText('14:37');expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
});

test.describe('touch calendar',()=>{
 test.use({hasTouch:true,viewport:{width:390,height:900}});
 test('hold and drag reschedules without opening the appointment dialog',async({page})=>{
  const writes=await fixture(page);await page.goto('/provider/calendar/?date='+date);
  const appointment=page.locator('.schedule-appointment');await appointment.scrollIntoViewIfNeeded();
  const cdp=await page.context().newCDPSession(page),scroll=page.locator('.schedule-scroll');
  const body=(await appointment.boundingBox())!,before=await scroll.evaluate(el=>el.scrollTop);
  await cdp.send('Input.dispatchTouchEvent',{type:'touchStart',touchPoints:[{x:body.x+body.width/2,y:body.y+15}]});
  for(const distance of [10,30,60,90])await cdp.send('Input.dispatchTouchEvent',{type:'touchMove',touchPoints:[{x:body.x+body.width/2,y:body.y+15-distance}]});
  await cdp.send('Input.dispatchTouchEvent',{type:'touchEnd',touchPoints:[]});
  await expect(page.locator('.schedule-drag-preview')).toHaveCount(0);expect(writes).toHaveLength(0);
  await expect.poll(()=>scroll.evaluate(el=>el.scrollTop)).toBeGreaterThan(before);
  // Chromium keeps fling momentum after touchEnd. Wait for the first gesture
  // to settle before repositioning: otherwise the second touch may stop the
  // fling instead of reaching the real drag handle.
  await expect.poll(() => scroll.evaluate(async el => {
   let previous = el.scrollTop;
   for (let frame = 0; frame < 8; frame++) {
    await new Promise<void>(resolve => requestAnimationFrame(() => resolve()));
    const current = el.scrollTop;
    if (Math.abs(current - previous) > 0.5) return false;
    previous = current;
   }
   return true;
  })).toBe(true);
  await scroll.evaluate(el=>{el.scrollTop=600});
  await appointment.scrollIntoViewIfNeeded();
  const a=(await appointment.locator('.schedule-drag-handle').boundingBox())!,column=(await page.locator('.schedule-column').boundingBox())!;
  await cdp.send('Input.dispatchTouchEvent',{type:'touchStart',touchPoints:[{x:a.x+a.width/2,y:a.y+8}]});
  const heldScroll=await scroll.evaluate(el=>el.scrollTop);
  await expect(page.locator('.schedule-drag-preview')).toBeVisible();
  await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));
  expect(await scroll.evaluate(el=>el.scrollTop)).toBe(heldScroll);
  await cdp.send('Input.dispatchTouchEvent',{type:'touchMove',touchPoints:[{x:a.x+a.width/2,y:column.y+660+8}]});
  await cdp.send('Input.dispatchTouchEvent',{type:'touchEnd',touchPoints:[]});
  await expect(appointment).toHaveAttribute('aria-label',/11:00/);await expect(page.getByRole('dialog')).toHaveCount(0);
  expect(writes[0].body).toEqual({date,start:'11:00'});
 });
});

for (const viewport of [{width:768,height:1024},{width:844,height:390},{width:1920,height:1080}]) {
 test(`calendar fills viewport at ${viewport.width}x${viewport.height}`, async ({page},info) => {
  await page.setViewportSize(viewport);await fixture(page);await page.goto('/provider/calendar/?date='+date);
  await expect(page.locator('.schedule-appointment')).toBeVisible();
  for(const view of ['روز','ماه']) {
   await page.getByRole('button',{name:view,exact:true}).click();
   const overflow=await page.evaluate(()=>({x:document.documentElement.scrollWidth>innerWidth,y:document.documentElement.scrollHeight>innerHeight}));
   expect(overflow).toEqual({x:false,y:false});
   await expect(page.getByRole('button',{name:'نوبت دستی',exact:true})).toBeInViewport();
   await expect(page.getByRole('button',{name:'بازهٔ بعدی'})).toBeInViewport();
  }
  await page.screenshot({path:info.outputPath('calendar-viewport.png'),fullPage:true});
 });
}

test('move conflict keeps the editor open until a deliberate fresh read and never replays the move',async({page})=>{
 const writes=await fixture(page);
 let moves=0,reads=0;
 page.on('request',req=>{if(req.url().includes('/calendar/range?'))reads++});
 await page.route('**/v1/provider/appointments/apt1/time',route=>{
  moves++;
  expect(route.request().method()).toBe('PATCH');
  expect(route.request().postDataJSON()).toEqual({date,start:'14:00'});
  expect(route.request().headers()['if-match']).toBeTruthy();
  return route.fulfill({status:409,json:{code:'shop.schedule_conflict',message:'تداخل'}});
 });
 await page.goto('/provider/calendar/?date='+date);
 await page.locator('.schedule-appointment').click();
 await page.getByRole('button',{name:'جابجایی',exact:true}).click();
 await setTime(page,'ساعت شروع','14','00');
 await page.getByRole('button',{name:'ذخیرهٔ زمان تازه'}).click();
 const dialog=page.getByRole('dialog');
 await expect(dialog.getByRole('alert')).toContainText('این بازه دیگر آزاد نیست');
 const before=reads;
 page.once('dialog',d=>d.accept());
 await dialog.getByRole('button',{name:'دیدن تقویم تازه و بستن فرم'}).click();
 await expect(dialog).toHaveCount(0);
 await expect.poll(()=>reads).toBeGreaterThan(before);
 await expect(page.locator('.schedule-appointment')).toHaveCount(1);
 expect(moves).toBe(1);
 expect(writes).toEqual([]);
});
