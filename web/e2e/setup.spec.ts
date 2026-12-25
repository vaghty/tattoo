import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile, readdir } from 'node:fs/promises';
import type { Workspace } from '../lib/api/contract';
import { dateLabel } from '../lib/format';

test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' }); } catch { await route.fulfill({ status: 404, body: '' }); }
  });
});
async function fixture(page: Page, full = false, customRequests = false) {
  let workspace: Workspace = { id: '', username: '', version: 1, published: false, document: { name: '', owner_name: '', address: '', neighborhood: '', bio: '', services: [], week: [], exceptions: [] } };
  if (full) workspace = { ...workspace, id: 'shop1', username: 'shop_arad', document: { ...workspace.document, name: 'آراد', owner_name: 'آراد', address: 'خیابان اول', neighborhood: 'تهران', services: [{ id: 'service1', name: 'کوتاهی مو', price_rial: '3000000', duration_minutes: 30, deposit_percent: 25, archived: false }], week: [{ day: 6, intervals: [{ start: '09:00', end: '18:00' }] }] } };
  if(customRequests)workspace.document.custom_requests_enabled=false;
  const writes: { path: string; body: any; key: string }[] = [];
  await page.route('**/v1/**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname;
    if (path.endsWith('/profile')) return route.fulfill({ json: { id: 'p1', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true } });
    if (path.endsWith('/workspace') && request.method() === 'GET') return route.fulfill({ json: workspace });
    if (path.includes('/workspace') && request.method() !== 'GET') {
      const body = request.postDataJSON(); writes.push({ path, body, key: request.headers()['idempotency-key'] });
      if (path.endsWith('/username')) workspace = { ...workspace, username: body.username, version: workspace.version + 1 };
      else workspace = { ...workspace, ...body, id: 'shop1', username: workspace.username || 'shop_arad', version: workspace.version + 1 };
      return route.fulfill({ json: workspace });
    }
    return route.fulfill({ json: { items: [], unread_count: 0 } });
  });
  return { writes, workspace: () => workspace };
}

test('provider completes setup with precise pricing, weekly breaks, username and publish', async ({ page }, info) => {
  const f = await fixture(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/setup/');
  await page.getByLabel('نام آرایشگاه (ضروری)', { exact: true }).fill('آرایشگاه آراد');
  await page.getByLabel('شهر و محله (ضروری)').fill('تهران، یوسف‌آباد');
  await page.getByLabel('آدرس دقیق (ضروری)').fill('خیابان اول، پلاک ۱۲');
  await page.getByRole('button', { name: 'ادامه' }).click();
  await page.getByRole('button', { name: 'کوتاهی مو', exact: true }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('قیمت (تومان)').fill('۲۵۰۰۰۰');
  await expect(dialog.getByLabel('قیمت (تومان)')).toHaveValue('250000');
  await expect(dialog.locator('.price-preview')).toContainText('250,000 تومان');
  await expect(dialog.locator('.price-preview')).toContainText('دویست و پنجاه هزار تومان');
  await dialog.getByRole('button', { name: '۴۵ دقیقه', exact: true }).click();
  await expect(dialog.getByText(/بیعانه|پیش‌پرداخت/)).toHaveCount(0);
  await page.screenshot({ path: info.outputPath('service-mobile.png') });
  await dialog.getByRole('button', { name: 'ادامه' }).click();
  await expect(dialog).toHaveCount(0);
  await page.getByRole('button', { name: 'تنظیم ساعت دلخواه' }).click();
  await page.getByRole('button', { name: 'افزودن استراحت برنامهٔ معمول بازه 1', exact: true }).click();
  await expect(page.locator('.schedule-template .break-preview')).toContainText('13:30 – 14:30');
  await page.getByRole('button', { name: 'اعمال به ۶ روز انتخاب‌شده' }).click();
  await page.getByRole('switch', { name: 'روز کاری پنجشنبه', exact: true }).uncheck();
  await page.getByRole('button', { name: 'ویرایش شنبه', exact: true }).click();
  await page.getByRole('button', { name: 'شروع شنبه بازه 1', exact: true }).click();
  await page.getByRole('radio', { name: 'ساعت 10', exact: true }).click();
  await page.getByRole('radio', { name: 'دقیقه 00', exact: true }).click();
  await expect(page.getByRole('button',{name:'شروع شنبه بازه 1',exact:true})).toContainText('10:00');
  await page.screenshot({ path: info.outputPath('hours-mobile.png'), fullPage: true });
  await expect(page.locator('body')).toHaveJSProperty('scrollWidth', 390);
  await page.getByRole('button', { name: 'ادامه' }).click();
  await page.getByRole('button', { name: 'تغییر آدرس صفحه (اختیاری)' }).click();
  await expect(page.getByRole('heading', { name: 'نام کاربری و آدرس عمومی صفحه' })).toBeVisible();
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).fill('arad-studio');
  await expect(page.getByRole('button', { name: 'انتشار صفحهٔ آرایشگاه' })).toBeDisabled();
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).blur();await page.getByRole('button',{name:'ذخیره نام کاربری',exact:true}).click();
  await expect(page.getByText('آدرس صفحه ذخیره شد.')).toBeVisible();
  await page.getByRole('button', { name: 'انتشار صفحهٔ آرایشگاه', exact: true }).click();
  await expect(page.getByRole('link', { name: 'دیدن صفحهٔ عمومی' })).toHaveAttribute('href', '/business/@arad-studio');
  expect(f.workspace().published).toBe(true);
  expect(f.workspace().document.services[0]).toMatchObject({ price_rial: '2500000', duration_minutes: 45, deposit_percent: 0 });
  expect(f.workspace().document.week.find(day => day.day === 4)?.intervals).toEqual([]);
  expect(f.workspace().document.week.find(day => day.day === 6)?.intervals[0].start).toBe('10:00');
  expect(f.writes.every(write => write.key)).toBe(true);
});

for (const timezoneId of ['Pacific/Honolulu', 'Pacific/Kiritimati']) {
  test.describe(timezoneId, () => {
    test.use({ timezoneId });
    test('Persian calendar keeps the same Tehran civil date and edits a closure', async ({ page }, info) => {
      const f = await fixture(page, true);
      await page.setViewportSize({ width: 320, height: 844 });
      await page.goto('/provider/hours/');
      await page.getByRole('button', { name: 'تاریخ استثنا انتخاب تاریخ شمسی', exact: true }).click();
      const calendar = page.getByRole('dialog',{ name: 'تاریخ استثنا', exact: true });
      const grid = calendar.getByRole('grid',{ name: 'روزهای تقویم شمسی' });
      await expect(grid).toBeVisible();
      await expect(grid.getByRole('gridcell',{ selected: true })).toHaveCount(0);
      await calendar.getByRole('combobox',{name:'سال تقویم'}).selectOption('1405');
      await calendar.getByRole('combobox',{name:'ماه تقویم'}).selectOption({label:'فروردین'});
      await page.screenshot({ path: info.outputPath('persian-calendar-320.png') });
      await grid.getByRole('button',{name:dateLabel('2026-03-21'),exact:true}).click();
      await page.getByRole('button', { name: 'افزودن این روز', exact: true }).click();
      await expect(page.locator('.exceptions-list')).toContainText('فروردین');
      expect(f.writes).toHaveLength(0);
      await page.getByRole('button',{name:'ذخیره تغییرات',exact:true}).click();
      await expect.poll(()=>f.writes.length).toBe(1);
      await expect(page.getByRole('status')).toContainText('پیشرفتت ذخیره شد');
      expect(f.workspace().document.exceptions).toEqual([{ date: '2026-03-21', intervals: [] }]);
      await page.locator('.exceptions-list').getByRole('button', { name: /ویرایش/ }).click();
      await page.getByRole('button', { name: 'ساعت کاری متفاوت', exact: true }).click();
      await page.getByRole('button', { name: 'به‌روزرسانی این روز' }).click();
      expect(f.writes).toHaveLength(1);
      await page.getByRole('button',{name:'ذخیره تغییرات',exact:true}).click();
      await expect.poll(()=>f.writes.length).toBe(2);
      await expect(page.getByRole('status')).toContainText('پیشرفتت ذخیره شد');
      await expect.poll(()=>f.workspace().document.exceptions[0].intervals).toEqual([{ start: '09:00', end: '18:00' }]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320);
    });
  });
}

test('invalid service price and overlapping schedule remain editable without saving', async ({ page }) => {
  const f = await fixture(page, true);
  await page.goto('/provider/services/');
  await page.getByRole('button', { name: 'ویرایش کوتاهی مو' }).click();
  await page.getByLabel('قیمت (تومان)').fill('100');
  await page.getByRole('button', { name: 'ادامه' }).click();
  await expect(page.getByRole('alert')).toContainText('قیمت باید بین ۲۰ هزار و ۱۰ میلیارد تومان باشد.');
  page.once('dialog', dialog => dialog.accept());
  await page.getByRole('button', { name: 'بستن', exact: true }).click();
  await page.goto('/provider/hours/');
  await page.getByRole('button', { name: 'ویرایش شنبه', exact: true }).click();
  await page.getByRole('button', { name: 'پایان شنبه بازه 1', exact: true }).click();
  await page.getByRole('radio', { name: 'ساعت 08', exact: true }).click();
  await page.getByRole('radio', { name: 'دقیقه 00', exact: true }).click();
  await expect(page.locator('.day-details').getByRole('alert')).toContainText('پایان هر بازه');
  await page.waitForTimeout(700);
  expect(f.writes).toHaveLength(0);
});

test('username errors retain the edit and an uncertain rename reuses its key', async ({ page }) => {
  const f = await fixture(page, true);
  const renames:{key:string;version:string;body:unknown}[]=[];
  page.on('request', request => {
    if(new URL(request.url()).pathname === '/v1/provider/workspace/username' && request.method()==='PATCH'){
      renames.push({key:request.headers()['idempotency-key'],version:request.headers()['if-match'],body:request.postDataJSON()});
    }
  });
  await page.goto('/provider/setup/');
  await page.getByRole('button', { name: 'تغییر آدرس صفحه (اختیاری)' }).click();
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).fill('taken-name');
  await page.route('**/v1/provider/workspace/username', route => route.fulfill({ status: 409, json: { code: 'shop.username_taken', message: 'این نام کاربری قبلاً انتخاب شده است.', request_id: 'test' } }));
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).blur();
  expect(renames).toHaveLength(0);
  await page.getByRole('button',{name:'ذخیره نام کاربری',exact:true}).click();
  await expect(page.locator('.request-state[role=alert]')).toContainText('قبلاً انتخاب');
  await expect(page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true })).toHaveValue('taken-name');
  await expect(page.getByRole('button', { name: 'انتشار صفحهٔ آرایشگاه' })).toBeDisabled();
  await page.unroute('**/v1/provider/workspace/username');
  const keys: string[] = [];
  await page.route('**/v1/provider/workspace/username', async route => {
    keys.push(route.request().headers()['idempotency-key']);
    if (keys.length === 1) return route.abort('failed');
    return route.fallback();
  });
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).fill('fresh-name');
  await page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true }).blur();
  expect(renames).toHaveLength(1);
  await page.getByRole('button',{name:'ذخیره نام کاربری',exact:true}).click();
  await expect(page.getByRole('button', { name: 'بررسی نتیجهٔ درخواست', exact: true })).toBeVisible();
  await expect(page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true })).toBeDisabled();
  await page.getByRole('button', { name: 'بررسی نتیجهٔ درخواست', exact: true }).click();
  await expect(page.getByText('آدرس صفحه ذخیره شد.')).toBeVisible();
  expect(keys).toHaveLength(2); expect(keys[0]).toBe(keys[1]);
  expect(renames).toHaveLength(3);
  expect(renames[1]).toMatchObject({body:{username:'fresh-name'},version:'"1"'});
  expect(renames[1].key).toBeTruthy();
  expect(renames[1]).toEqual(renames[2]);
  expect(renames[1].key).not.toEqual(renames[0].key);
  expect(f.workspace().username).toBe('fresh-name');
  await expect(page.getByRole('button', { name: 'انتشار صفحهٔ آرایشگاه' })).toBeEnabled();
});

test('desktop schedule and calendar keyboard dismissal keep focus and fit the viewport', async ({ page }, info) => {
  await fixture(page, true);
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/provider/hours/');
  const trigger = page.getByRole('button', { name: 'تاریخ استثنا انتخاب تاریخ شمسی', exact: true });
  await trigger.click();
  await expect(page.getByRole('grid',{name:'روزهای تقویم شمسی'})).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.locator('.date-popover')).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await page.screenshot({ path: info.outputPath('schedule-desktop.png'), fullPage: true });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(1280);
});

test('details stay local on blur and rejected saves preserve the field and step', async ({page}) => {
  const f=await fixture(page);
  await page.goto('/provider/setup/');
  const name=page.getByLabel('نام آرایشگاه (ضروری)',{exact:true});
  await name.fill('آرایشگاه تازه');
  await name.blur();
  await page.waitForTimeout(500);expect(f.writes).toHaveLength(0);
  await page.locator('[name=address]').fill('خیابان اول');await page.locator('[name=neighborhood]').fill('تهران');
  await expect(page.getByRole('button',{name:'ذخیرهٔ تغییرات',exact:true})).toHaveCount(0);
  await page.route('**/v1/provider/workspace',async route=>{
    if(route.request().method()==='POST')return route.fulfill({status:422,json:{code:'shop.invalid',message:'نام آرایشگاه معتبر نیست.',request_id:'autosave-test'}});
    return route.fallback();
  });
  await name.fill('نام ردشده');
  await name.blur();await page.getByRole('button',{name:'ادامه',exact:true}).click();
  await expect(page.locator('.request-state[role=alert]')).toContainText('نام آرایشگاه معتبر نیست.');
  await expect(name).toHaveValue('نام ردشده');
  await expect(name).toBeFocused();
  await expect(page.locator('.setup-section-label')).toContainText('آرایشگاه تو');
});

test('service edits stay local until submission', async ({page})=>{
  const f=await fixture(page,true);
  await page.goto('/provider/services/');
  await page.getByRole('button',{name:'ویرایش کوتاهی مو'}).click();
  const dialog=page.getByRole('dialog'),name=dialog.getByLabel('نام خدمت ضروری',{exact:true});
  await name.fill('کوتاهی تازه');await name.blur();
  await page.waitForTimeout(500);expect(f.writes).toHaveLength(0);
  await expect(dialog).toBeVisible();
  await expect(name).toHaveValue('کوتاهی تازه');
  await dialog.getByRole('button',{name:'ادامه',exact:true}).click();
  await expect(dialog).toHaveCount(0);expect(f.workspace().document.services[0].name).toBe('کوتاهی تازه');
});

for (const width of [320, 768]) {
  test(`quick start reaches publication in three stages at ${width}px`, async ({page}) => {
    const f = await fixture(page);
    await page.setViewportSize({width,height:900});
    await page.emulateMedia({colorScheme:width===320?'dark':'light',reducedMotion:'reduce'});
    await page.goto('/provider/setup/');
    await expect(page.getByRole('list',{name:'مراحل آماده‌سازی'}).getByRole('listitem')).toHaveCount(3);
    await expect(page.getByLabel('نام و نام خانوادگی آرایشگر (ضروری)')).toHaveValue('آراد');
    await expect(page.getByLabel('معرفی کوتاه',{exact:true})).not.toBeVisible();
    await page.getByLabel('نام آرایشگاه (ضروری)',{exact:true}).fill('آرایشگاه نمونه');
    await page.getByLabel('شهر و محله (ضروری)').fill('تهران');
    await page.getByLabel('آدرس دقیق (ضروری)').fill('خیابان اول');
    await page.getByRole('button',{name:'ادامه',exact:true}).click();
    await expect(page.locator('.setup-section-label')).toBeFocused();
    await page.getByRole('button',{name:'کوتاهی مو',exact:true}).click();
    const dialog=page.getByRole('dialog');
    await dialog.getByLabel('قیمت (تومان)').fill('۲۵۰۰۰۰');
    await dialog.getByRole('button',{name:'ادامه',exact:true}).click();
    await expect(dialog).toHaveCount(0);
    expect(f.workspace().document.week).toEqual([]);
    expect(f.workspace().published).toBe(false);
    await page.getByRole('button',{name:'استفاده از ساعت پیشنهادی'}).click();
    await page.getByRole('button',{name:'ادامه',exact:true}).click();
    await expect(page.locator('.setup-section-label')).toContainText('مرحلهٔ ۳ از ۳');
    await expect(page.locator('.setup-section-label')).toBeFocused();
    await expect(page.getByRole('textbox', { name: 'نام کاربری ضروری', exact: true })).toHaveCount(0);
    expect(f.workspace().published).toBe(false);
    expect(f.writes.every(write => write.path !== '/v1/provider/workspace/username')).toBe(true);
    await page.getByRole('button',{name:'انتشار صفحهٔ آرایشگاه',exact:true}).click();
    await expect(page.getByRole('link',{name:'دیدن صفحهٔ عمومی'})).toHaveAttribute('href','/business/@shop_arad');
    expect(f.workspace().published).toBe(true);
    expect(f.workspace().document.week.find(day=>day.day===5)?.intervals).toEqual([]);
    expect(f.workspace().document.week.find(day=>day.day===6)?.intervals).toEqual([{start:'09:00',end:'18:00'}]);
    expect(f.writes.filter(write=>write.body.published)).toHaveLength(1);
    expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBe(width);
  });
}

test('draft resumes at the first missing stage and keeps the Pro checkout return', async ({page}) => {
  const f=await fixture(page);
  await page.goto('/provider/setup/?ref=partner-ard&return=pro');
  const name=page.getByLabel('نام آرایشگاه (ضروری)',{exact:true});
  await name.fill('آرایشگاه نمونه');
  await name.blur();
  expect(f.writes).toHaveLength(0);page.once('dialog',d=>d.accept());
  await page.reload();
  await expect(page.locator('.setup-section-label')).toContainText('مرحلهٔ ۱ از ۳');
  await expect(name).toHaveValue('آرایشگاه نمونه');
  await page.getByLabel('شهر و محله (ضروری)').fill('تهران');
  await page.getByLabel('آدرس دقیق (ضروری)').fill('خیابان اول');
  await page.getByRole('button',{name:'ادامه',exact:true}).click();
  await expect(page.locator('.setup-section-label')).toContainText('مرحلهٔ ۲ از ۳');
  await page.reload();
  await expect(page.locator('.setup-section-label')).toContainText('مرحلهٔ ۲ از ۳');
  await expect(page.getByRole('link',{name:'ادامهٔ خرید پرو'})).toHaveAttribute('href','/provider/subscription/?ref=partner-ard');
  expect(f.writes.some(write=>write.body.published)).toBe(false);
});


test('lazy service editor preserves keyboard trap, dirty discard and opener focus',async({page})=>{
 const f=await fixture(page,true);
 await page.setViewportSize({width:320,height:680});
 await page.goto('/provider/services/');
 const opener=page.getByRole('button',{name:'ویرایش کوتاهی مو'});
 await opener.focus();await page.keyboard.press('Enter');
 const dialog=page.getByRole('dialog',{name:'ویرایش خدمت',exact:true});
 await expect(dialog).toBeVisible();
 for(let i=0;i<20;i++){
  await page.keyboard.press(i%2?'Tab':'Shift+Tab');
  expect(await dialog.evaluate(el=>el.contains(document.activeElement))).toBe(true);
 }
 const input=dialog.getByLabel('نام خدمت ضروری',{exact:true});
 await input.fill('پیش‌نویس خدمت');
 page.once('dialog',event=>event.dismiss());
 await page.keyboard.press('Escape');
 await expect(dialog).toBeVisible();await expect(input).toHaveValue('پیش‌نویس خدمت');
 expect(f.writes).toHaveLength(0);
 page.once('dialog',event=>event.accept());
 await page.keyboard.press('Escape');
 await expect(dialog).toHaveCount(0);await expect(opener).toBeFocused();
 expect(f.writes).toHaveLength(0);
 await page.keyboard.press('Enter');
 await expect(input).toHaveValue('کوتاهی مو');
 await page.keyboard.press('Escape');
 await expect(dialog).toHaveCount(0);await expect(opener).toBeFocused();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth)).toBe(320);
});


test('cold service editor blocks page saves, allows keyboard cancel and restores opener',async({page})=>{
 test.skip(process.env.PLAYWRIGHT_EXPORT!=='1','Requires exact production export chunk');
 const f=await fixture(page,true,true);
 const dir=resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out','_next/static/chunks');
 const names=(await readdir(dir)).filter(name=>name.endsWith('.js'));
 const marker='قیمت و زمان را روشن کن';
 const matches=(await Promise.all(names.map(async name=>(await readFile(resolve(dir,name),'utf8')).includes(marker)?name:null))).filter(Boolean);
 expect(matches).toHaveLength(1);
 let release!:()=>void,requested!:()=>void;
 const gate=new Promise<void>(r=>{release=r}),asked=new Promise<void>(r=>{requested=r});
 await page.route('**/'+matches[0],async route=>{requested();await gate;return route.fallback()});
 try{
  await page.setViewportSize({width:320,height:680});await page.goto('/provider/services/');
  await page.getByLabel('پذیرش درخواست اختصاصی').check();
  const save=page.locator('.save-bar button').filter({hasText:'ذخیره تغییرات'});
  await expect(save).toBeEnabled();
  const opener=page.getByRole('button',{name:'ویرایش کوتاهی مو'});await opener.click();await asked;
  const loading=page.getByRole('dialog',{name:'آماده‌سازی ویرایش خدمت'});
  await expect(loading.getByRole('status')).toContainText('در حال آماده‌کردن فرم خدمت');
  await expect(save).toBeDisabled();
  const cancel=loading.getByRole('button',{name:'انصراف'});
  await expect(cancel).toBeFocused();await page.keyboard.press('Tab');await expect(cancel).toBeFocused();
  expect(f.writes).toHaveLength(0);
  await page.keyboard.press('Escape');await expect(loading).toHaveCount(0);await expect(opener).toBeFocused();
  await expect(save).toBeEnabled();expect(f.writes).toHaveLength(0);
  await page.keyboard.press('Enter');await expect(loading).toBeVisible();
  // Observe both intentionally distinct dialog identities across the actual
  // delayed module/portal handoff, at animation frames and keyboard events.
  await page.evaluate(()=>{
   const probe={frames:0,keys:0,misses:[] as string[],raf:0,stop:false,key:()=>{}};
   const sample=(kind:string)=>{
    const dialogs=[...document.querySelectorAll('[role=dialog]:not([aria-hidden=true])')];
    if(!dialogs.some(el=>el.contains(document.activeElement)))probe.misses.push(kind+':'+document.activeElement?.tagName);
   };
   const frame=()=>{if(probe.stop)return;probe.frames++;sample('frame');probe.raf=requestAnimationFrame(frame)};
   probe.key=()=>{probe.keys++;sample('key')};document.addEventListener('keydown',probe.key,true);
   (window as Window&{serviceHandoffProbe?:typeof probe}).serviceHandoffProbe=probe;probe.raf=requestAnimationFrame(frame);
  });
  await page.keyboard.press('Tab');release();await page.keyboard.press('Shift+Tab');
  const editor=page.getByRole('dialog',{name:'ویرایش خدمت',exact:true});await expect(editor).toBeVisible();
  await expect(loading).toHaveCount(0);await page.keyboard.press('Tab');
  expect(await editor.evaluate(el=>el.contains(document.activeElement))).toBe(true);
  const continuity=await page.evaluate(()=>{
   const probe=(window as Window&{serviceHandoffProbe?:{frames:number;keys:number;misses:string[];raf:number;stop:boolean;key:()=>void}}).serviceHandoffProbe!;
   probe.stop=true;cancelAnimationFrame(probe.raf);document.removeEventListener('keydown',probe.key,true);
   return {frames:probe.frames,keys:probe.keys,misses:probe.misses};
  });
  expect(continuity.frames).toBeGreaterThan(0);expect(continuity.keys).toBeGreaterThanOrEqual(3);expect(continuity.misses).toEqual([]);
  await expect(editor.getByLabel('نام خدمت ضروری')).toHaveValue('کوتاهی مو');await expect(save).toBeDisabled();
  await page.keyboard.press('Escape');await expect(editor).toHaveCount(0);await expect(opener).toBeFocused();
  await expect(save).toBeEnabled();expect(f.writes).toHaveLength(0);
 }finally{release()}
});
