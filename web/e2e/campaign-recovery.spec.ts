import { test, expect, type Page } from '@playwright/test';
import { resolve, extname } from 'node:path';
import { readFile } from 'node:fs/promises';

test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  await page.route('**/*', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + decodeURIComponent(path) + (path.endsWith('/') ? 'index.html' : ''));
    if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try {
      await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' });
    } catch {
      await route.fulfill({ status: 404, body: '' });
    }
  });
});

async function fixture(page: Page, enabled = true, recovery = true, pro = false) {
  const state = { enabled, recovery, delivered: 0 };
  const mutations: string[] = [];
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    const method = route.request().method();
    if (method !== 'GET') mutations.push(path);
    const send = (json: unknown) => route.fulfill({ json });
    if (path.endsWith('/profile')) return send({ id: 'p1', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'fixture', memberships: [], test_mode: false });
    if (path.endsWith('/workspace')) return send({ id: 's1', username: 'arad', version: 1, published: true, document: { name: 'آرایشگاه آراد', services: [], week: [], exceptions: [] } });
    if (path === '/v1/provider/campaigns' && method === 'GET') return send({
      available: 94, reserved: 3, price_rial: '10000', enabled: state.enabled, recovery_enabled: state.recovery,
      ...(pro ? { paid_available: 92, monthly_allowance: { quantity: 100, available: 2, ends_at: '2027-01-03T11:00:00Z' } } : {}),
      items: [{ id: 'cmp_old', title: 'پیام در حال پیگیری', message: 'سلام', client_ids: ['c1'], state: 'sending', version: 2, recipients: 2, accepted: 1, delivered: state.delivered, failed: 0, unresolved: 1, credits: 6 }],
    });
    if(path==='/v1/provider/wallet')return send({available_rial:'5000000',spending_rial:'2000000',held_rial:'0',transactions:[],payments:[],outgoing:[],kyc:{state:'missing',last4:'',error_code:''},payments_enabled:true,refunds_enabled:true,payouts_enabled:false,kyc_enabled:false});
    if(path.endsWith('/recipients'))return send({items:[{id:'1',name:'علی',state:'delivered',segments:3,error_code:'0',vendor_status:10,submitted_at:null,accepted_at:null},{id:'2',name:'رضا',state:'undelivered',segments:3,error_code:'0',vendor_status:14,submitted_at:null,accepted_at:null}],next_cursor:''});
    if(path==='/v1/provider/sms/contact')return send({phone:'+989120000000'});
    if(path==='/v1/provider/sms/credits')return send({items:[],next_cursor:''});
    if (path.endsWith('/campaigns/audience')) return send({ items: [{ id: 'c1', name: 'علی', consent: true, opted_out: false }] });
    if (path === '/v1/provider/campaigns' && method === 'POST') return send({ id: 'cmp_new', version: 1 });
    if (path.endsWith('/estimate')) return send({ recipients: 1, excluded: 0, credits: 3, token: 'proof', ...(pro ? { included_credits: 2, paid_credits: 1 } : {}), preview: 'آرایشگاه آراد\nسلام\nلغو: https://example.test/unsubscribe/' });
    return send({ items: [], unread_count: 0, revision: '1' });
  });
  return { state, mutations };
}

test('disabling after preview blocks new sends while delivery history keeps updating', async ({ page }, info) => {
  await page.clock.install();
  const f = await fixture(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/provider/campaigns/');
  await page.getByRole('checkbox', { name: 'انتخاب علی' }).check();
  await page.getByLabel('عنوان برای خودت').fill('دعوت دوباره');
  await page.getByLabel('متن پیام').fill('سلام');
  await page.getByRole('button', { name: 'ذخیره و بررسی هزینه' }).click();
  const send = page.getByRole('button', { name: 'تأیید و ارسال' });
  await expect(send).toBeEnabled();
  const history = page.locator('article').filter({ hasText: 'پیام در حال پیگیری' });
  await expect(history.locator('.money-stats div').filter({ hasText: 'رسیده' }).locator('strong')).toHaveText('0');

  f.state.enabled = false;
  f.state.delivered = 1;
  await page.clock.runFor(16000);
  await expect(send).toBeDisabled();
  await expect(page.getByText('پیگیری پیام‌های ارسال‌شده ادامه دارد؛ پذیرش و رسیدن پیام را در سابقه ببین.')).toBeVisible();
  await expect(history.locator('.money-stats div').filter({ hasText: 'رسیده' }).locator('strong')).toHaveText('1');
  await page.getByText('افزایش اعتبار پیامک', { exact: true }).click();
  await expect(page.getByRole('button', { name: 'خرید اعتبار' })).toBeDisabled();
  expect(f.mutations).toEqual(['/v1/provider/campaigns']);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('campaign-admission-paused.png'), fullPage: true });
});

test('disabled environment without credentials preserves readable history and explains recovery', async ({ page }, info) => {
  const f = await fixture(page, false, false);
  await page.setViewportSize({ width: 320, height: 844 });
  await page.goto('/provider/campaigns/');
  await expect(page.getByText('خرید اعتبار و ارسال تازه متوقف است. پیام‌های در صف تا فعال‌شدن دوباره متوقف می‌مانند.')).toBeVisible();
  await expect(page.getByText('پیگیری خودکار در این محیط فعال نیست. برای پیام‌های نامشخص با پشتیبانی هماهنگ کن.')).toBeVisible();
  await expect(page.getByText('پیام در حال پیگیری', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'ذخیره و بررسی هزینه' })).toBeDisabled();
  await expect(page.getByRole('checkbox', { name: 'انتخاب علی' })).toBeDisabled();
  expect(f.mutations).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('campaign-recovery-unavailable.png'), fullPage: true });
});

test('wallet credit purchase explicitly uses earned funds',async({page})=>{
 await fixture(page);let command:unknown=null;
 await page.route('**/v1/provider/wallet/sms',async route=>{command=route.request().postDataJSON();await route.fulfill({json:{state:'paid',id:'credit1'}})});
 await page.goto('/provider/campaigns/');await page.getByText('افزایش اعتبار پیامک',{exact:true}).click();await page.getByLabel('روش خرید').selectOption('earned');await page.getByLabel('تعداد پیامک').fill('20');await page.getByRole('button',{name:'خرید اعتبار',exact:true}).click();await expect.poll(()=>command).toEqual({quantity:20,source:'earned'});
});
test('all-client selection reaches the server and shows the planned credit use',async({page})=>{
 await fixture(page);let command:Record<string,unknown>|null=null;
 await page.route('**/v1/provider/campaigns',async route=>{if(route.request().method()!=='POST')return route.fallback();command=route.request().postDataJSON();await route.fulfill({json:{id:'cmp_new',version:1}})});
 await page.goto('/provider/campaigns/');await page.getByRole('checkbox',{name:'انتخاب همه مشتری‌های واجد شرایط'}).check();await page.getByLabel('عنوان برای خودت').fill('دعوت');await page.getByLabel('متن پیام').fill('سلام');await page.getByRole('button',{name:'ذخیره و بررسی هزینه'}).click();await expect.poll(()=>command?.all_clients).toBe(true);await expect(page.getByText(/مصرف اعتبار:.*۳ بخش خریداری‌شده/)).toBeVisible();
});
test('recipient history distinguishes delivered and vendor-blocked messages',async({page},info)=>{
 await fixture(page);await page.setViewportSize({width:390,height:844});await page.goto('/provider/campaigns/');await page.getByRole('button',{name:'وضعیت گیرنده‌ها'}).click();await expect(page.locator('.sms-recipient-list').getByText('رسیده',{exact:true})).toBeVisible();await expect(page.locator('.sms-recipient-list').getByText('مسدود',{exact:true})).toBeVisible();expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);await page.screenshot({path:info.outputPath('sms-recipient-history.png'),fullPage:true});
});

test('Pro allowance separates monthly and purchased credits on mobile', async ({page}) => {
  await fixture(page, true, true, true);
  await page.setViewportSize({width: 320, height: 844});
  await page.goto('/provider/campaigns/');
  const allowance = page.getByRole('region', {name:'اعتبار ماهانه پرو'});
  await expect(allowance).toContainText('۲ از ۱۰۰ بخش');
  await expect(allowance).toContainText('۹۲ بخش اعتبار خریداری‌شده بدون انقضا');
  await page.getByRole('checkbox', {name:'انتخاب علی'}).check();
  await page.getByLabel('عنوان برای خودت').fill('یادآوری');
  await page.getByLabel('متن پیام').fill('سلام');
  await page.getByRole('button', {name:'ذخیره و بررسی هزینه'}).click();
  await expect(page.getByText(/مصرف اعتبار:.*۲ بخش پرو · ۱ بخش خریداری‌شده/)).toBeVisible();
  await expect(page.getByRole('button', {name:'تأیید و ارسال'})).toBeEnabled();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
