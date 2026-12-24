import { expect, test, type Page } from '@playwright/test';
import type { Appointment } from '../lib/api/contract';
import { premiumFixture } from './helpers/premium-fixture';
import { addDays } from '../components/calendar/model';
import { dateLabel, today } from '../lib/format';

const date = addDays(today(), 2);

function appointment(id: string, name: string, start: string, end: string, status: Appointment['status']): Appointment {
  return {
    id, client_id: id, client_name: name, service_id: 'hair',
    service_name: 'کوتاهی مو', price_rial: '3000000', version: 1,
    starts_at: date + 'T' + start + ':00+03:30', ends_at: date + 'T' + end + ':00+03:30', status,
  };
}

async function setupCalendar(page: Page, beforeRange?: (from: string, to: string) => boolean | void | Promise<boolean | void>) {
  await premiumFixture(page);
  await page.route('**/v1/provider/calendar/range?*', async route => {
    const url = new URL(route.request().url());
    const from = url.searchParams.get('from')!;
    const to = url.searchParams.get('to')!;
    if (await beforeRange?.(from, to)) return route.fulfill({
      status: 503,
      json: { code: 'calendar.unavailable', message: 'خواندن روز ممکن نشد.', request_id: 'calendar-deep-link-fixture' },
    });
    const days = [];
    for (let day = from; day <= to; day = addDays(day, 1)) {
      days.push({
        date: day,
        spans: [{ start: '08:00', end: '10:00', state: 'free' }],
        appointments: day === date ? [
          appointment('apt_latest', 'مهسا احمدی', '11:00', '11:30', 'pending'),
          appointment('apt_cancelled', 'این نام لغو شده', '09:30', '10:00', 'cancelled'),
          appointment('apt_earliest', 'علی رضایی', '10:00', '10:30', 'confirmed'),
        ] : [],
      });
    }
    return route.fulfill({ json: { days } });
  });
}

for (const width of [320, 768]) {
  test(`calendar agenda at ${width}px preserves date, accessible actions and the time grid`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light', reducedMotion: 'reduce' });
    await setupCalendar(page);
    await page.goto('/provider/calendar/?date=' + date);
    const tools = page.locator('.calendar-workspace-actions');
    await expect(tools.getByRole('link', { name: 'تاریخچهٔ نوبت‌ها' })).toHaveAttribute('href', '/provider/calendar/history/');
    await expect(tools.getByRole('link', { name: 'ویرایش ساعت کاری' })).toHaveAttribute('href', '/provider/hours/');
    await expect(tools.getByRole('button', { name: 'نوبت دستی' })).toBeEnabled();

    const modes = page.getByRole('group', { name: 'نمای تقویم' });
    await modes.getByRole('button', { name: 'فهرست' }).click();
    await expect(modes.getByRole('button', { name: 'فهرست' })).toHaveAttribute('aria-pressed', 'true');
    const agenda = page.getByRole('region', { name: 'برنامهٔ روز' });
    await expect(agenda).toContainText(dateLabel(date));
    const rows = agenda.getByRole('list').getByRole('button');
    await expect(rows).toHaveCount(2);
    await expect(rows.first()).toContainText('علی رضایی');
    await expect(rows.last()).toContainText('در انتظار پرداخت');
    await expect(agenda).not.toContainText('این نام لغو شده');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
    await rows.first().focus();
    await rows.first().press('Enter');
    await expect(page.getByRole('dialog')).toContainText('علی رضایی');
    await page.keyboard.press('Escape');
    await expect(rows.first()).toBeFocused();
    await page.getByRole('button', { name: 'بازهٔ بعدی' }).click();
    await expect(agenda).toContainText(dateLabel(addDays(date, 1)));
    await expect(agenda.getByText('برای این روز نوبتی ثبت نشده.')).toBeVisible();
    await agenda.getByRole('button', { name: 'دیدن جدول ساعت‌ها' }).click();
    await expect(modes.getByRole('button', { name: 'روز' })).toHaveAttribute('aria-pressed', 'true');
    await expect(page.locator('.schedule-column')).toHaveAttribute('data-date', addDays(date, 1));
  });
}

test('calendar keeps an actionable retry when a day fails to load', async ({ page }) => {
  await setupCalendar(page);
  await page.route(url => url.pathname === '/v1/provider/calendar/range' && url.searchParams.get('from') === date && url.searchParams.get('to') === date, route =>
    route.fulfill({ status: 503, json: { code: 'calendar.unavailable', message: 'خواندن روز ممکن نشد.', request_id: 'agenda-fixture' } }), { times: 1 });
  await page.goto('/provider/calendar/?date=' + date);
  const retry = page.getByRole('alert').filter({ hasText: 'خواندن روز ممکن نشد.' });
  await expect(retry).toBeVisible();
  await page.getByRole('button', { name: 'فهرست', exact: true }).click();
  await retry.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.getByRole('region', { name: 'برنامهٔ روز' })).toContainText('علی رضایی');
  await expect(retry).toHaveCount(0);
});

function blockInitialRange() {
  let release!: () => void;
  const wait = new Promise<void>(resolve => { release = resolve; });
  return { wait, release };
}

async function gridEffects(page: Page) {
  await expect(page.getByRole('region', { name: 'تقویم مدیریت نوبت‌ها' })).toBeVisible();
  // Let the dynamically mounted grid subscribe while the first response is held.
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
}

test('mobile appointment deep link loads its day once and refreshes independently', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  const held = blockInitialRange();
  const exactReads: string[] = [];
  await setupCalendar(page, async (from, to) => {
    if (from !== date || to !== date) return;
    exactReads.push(from);
    await held.wait;
  });
  const appointmentWrites: string[] = [];
  page.on('request', request => {
    if (new URL(request.url()).pathname.startsWith('/v1/provider/appointments') && request.method() !== 'GET')
      appointmentWrites.push(request.method());
  });
  try {
    await page.goto('/provider/calendar/?date=' + date + '&appointment=apt_cancelled', { waitUntil: 'domcontentloaded' });
    await gridEffects(page);
  } finally { held.release(); }
  const dialog = page.getByRole('dialog', { name: 'جزئیات نوبت' });
  await expect(dialog).toContainText('این نام لغو شده');
  await expect(dialog).toContainText('لغو شده؛ زمان نوبت آزاد است');
  await expect(page.locator('.schedule-column[data-date="' + date + '"]')).toBeVisible();
  expect(exactReads.length).toBe(1);
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: 'به‌روزرسانی تقویم' }).click();
  await expect.poll(() => exactReads.length).toBe(2);
  await expect(page.getByRole('button', { name: 'به‌روزرسانی تقویم' })).toBeEnabled();
  await expect(page.locator('.schedule-column')).not.toContainText('این نام لغو شده');
  await expect(dialog).toHaveCount(0);
  expect(appointmentWrites).toEqual([]);
});

test('moving to a different day dismisses an unresolved appointment deep link', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  const held = blockInitialRange();
  await setupCalendar(page, async (from, to) => {
    if (from === date && to === date) await held.wait;
  });
  try {
    await page.goto('/provider/calendar/?date=' + date + '&appointment=apt_earliest', { waitUntil: 'domcontentloaded' });
    await gridEffects(page);
    const original = page.waitForResponse(res => {
      const url = new URL(res.url());
      return url.pathname === '/v1/provider/calendar/range' && url.searchParams.get('from') === date && url.searchParams.get('to') === date;
    });
    await page.getByRole('button', { name: 'بازهٔ بعدی' }).click();
    await expect(page.locator('.schedule-column')).toHaveAttribute('data-date', addDays(date, 1));
    held.release();
    await (await original).finished();
    await gridEffects(page);
    await expect(page.getByRole('dialog', { name: 'جزئیات نوبت' })).toHaveCount(0);
    await expect(page.locator('.schedule-column')).toHaveAttribute('data-date', addDays(date, 1));
  } finally { held.release(); }
});

test('a failed shared appointment day read keeps one actionable grid retry', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  const held = blockInitialRange();
  let reads = 0;
  await setupCalendar(page, async (from, to) => {
    if (from !== date || to !== date) return;
    const first = ++reads === 1;
    await held.wait;
    return first;
  });
  try {
    await page.goto('/provider/calendar/?date=' + date + '&appointment=apt_earliest', { waitUntil: 'domcontentloaded' });
    await gridEffects(page);
  } finally { held.release(); }
  const alerts = page.getByRole('alert').filter({ hasText: 'خواندن روز ممکن نشد.' });
  await expect(alerts).toHaveCount(1);
  expect(reads).toBe(1);
  await alerts.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.locator('.schedule-column')).toContainText('علی رضایی');
  await expect(alerts).toHaveCount(0);
  expect(reads).toBe(2);
});

for (const width of [320,1280]) {
 test('keyboard agenda selects free and closed intervals without a write at '+width,async({page})=>{
  await page.setViewportSize({width,height:800});
  await setupCalendar(page);
  const writes:string[]=[];
  page.on('request',req=>{if(req.url().includes('/v1/provider/')&&req.method()!=='GET')writes.push(req.url())});
  await page.route('**/v1/provider/calendar/range?*',route=>route.fulfill({json:{days:[{
   date,appointments:[],spans:[
    {start:'08:00',end:'10:00',state:'free'},
    {start:'10:00',end:'10:05',state:'closed'},
    {start:'10:05',end:'10:30',state:'locked'}
   ]
  }]}}));
  await page.goto('/provider/calendar/?date='+date);
  await page.getByRole('group',{name:'نمای تقویم'}).getByRole('button',{name:'فهرست'}).press('Enter');
  if(width===320)await page.addStyleTag({content:'html {font-size:125% !important}'});
  const agenda=page.getByRole('region',{name:'برنامهٔ روز'});
  await expect(agenda.getByRole('combobox')).toHaveCount(2);
  for(const [state,range] of [['آزاد','09:55 — 10:00'],['بسته','10:00 — 10:05']]){
   const select=agenda.getByRole('combobox',{name:new RegExp(state)});
   const open=agenda.getByRole('button',{name:'انتخاب بازهٔ '+state});
   for(const target of [select,open])expect(await target.evaluate(node=>node.getBoundingClientRect().height)).toBeGreaterThanOrEqual(44);
   await select.press('End');
   await open.press('Enter');
   await expect(page.getByRole('dialog').locator('.calendar-allocation')).toContainText(range);
   await page.keyboard.press('Escape');
   await expect(open).toBeFocused();
  }
  expect(await agenda.evaluate(node=>node.scrollWidth<=node.clientWidth+1)).toBe(true);
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
  expect(writes).toEqual([]);
 });
}

test('calendar completion creates no collection and legacy paid receipts stay readable',async({page})=>{
  await premiumFixture(page);
  const day=today();
  const old={...appointment('apt_old','مشتری قدیمی','09:00','09:30','completed'),starts_at:day+'T09:00:00+03:30',ends_at:day+'T09:30:00+03:30',payment_mode:'manual',online_rial:'1000000',offline_rial:'700000'};
  const current={...appointment('apt_now','مشتری تازه','10:00','10:30','in_progress'),starts_at:day+'T10:00:00+03:30',ends_at:day+'T10:30:00+03:30',payment_mode:'none'};
  const writes:{path:string;body:unknown}[]=[];
  await page.route('**/v1/provider/calendar/range?*',route=>route.fulfill({json:{days:[{date:day,spans:[{start:'09:00',end:'19:00',state:'free'}],appointments:[old,current]}]}}));
  await page.route('**/v1/provider/appointments/apt_now',route=>{
    writes.push({path:new URL(route.request().url()).pathname,body:route.request().postDataJSON()});
    return route.fulfill({json:{id:'apt_now',status:'completed'}});
  });
  await page.route('**/v1/provider/appointments/*/cash',route=>{
    writes.push({path:new URL(route.request().url()).pathname,body:route.request().postDataJSON()});
    return route.fulfill({status:403,json:{code:'test.forbidden'}});
  });
  await page.goto('/provider/calendar/?date='+day);
  await page.getByRole('group',{name:'نمای تقویم'}).getByRole('button',{name:'فهرست'}).click();
  await page.getByRole('region',{name:'برنامهٔ روز'}).getByRole('button',{name:/مشتری قدیمی/}).click();
  const dialog=page.getByRole('dialog');
  await expect(dialog.getByText(/آنلاین:.*حضوری:/)).toBeVisible();
  await expect(dialog.getByRole('button',{name:'ثبت دریافت حضوری'})).toHaveCount(0);
  await page.keyboard.press('Escape');
  await page.getByRole('region',{name:'برنامهٔ روز'}).getByRole('button',{name:/مشتری تازه/}).click();
  await dialog.getByRole('button',{name:'پایان خدمت',exact:true}).click();
  await expect(dialog.getByLabel('مبلغ دریافت‌شده (تومان)')).toHaveCount(0);
  await dialog.getByRole('button',{name:'تأیید و ذخیره',exact:true}).click();
  await expect(page.getByRole('status').filter({hasText:'وضعیت نوبت ذخیره شد.'})).toBeVisible();
  expect(writes).toEqual([{path:'/v1/provider/appointments/apt_now',body:{status:'completed',collected_rial:'0'}}]);
});
