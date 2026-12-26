import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

// Synthetic read-only account snapshots. These never create an order, grant,
// purchase, payment, entitlement or running application process.
const inactive = {
  server_now: '2026-11-14T12:00:00Z', business_id: 'business-a', status: 'inactive',
  sales_enabled: false, checkout_enabled: false, admission_reason: 'integration_pending',
  policy_version: 'private-policy-version', policy_pending: ['private-policy-gate'],
  effective: false, effective_until: null, orders: [], grants: [],
};
const history = {
  ...inactive, status: 'active', effective: true, effective_until: '2027-02-14T06:30:00Z',
  orders: [
    { id: 'order_previous_owner', plan: 'basic', paid_months: 3, price_rial: '9900000', granted_bonus_months: 0, state: 'paid', version: 1, created_at: '2026-11-14T09:00:00Z' },
    { id: 'order_review', plan: 'basic', paid_months: 1, price_rial: '3300000', granted_bonus_months: 0, state: 'review', version: 2, created_at: '2026-11-14T10:00:00Z' },
  ],
  grants: [
    { id: 'grant_paid', source_kind: 'paid', state: 'active', months: 3, starts_at: '2026-11-14T06:30:00Z', ends_at: '2027-02-14T06:30:00Z', anchor_at: '2026-11-14T06:30:00Z', version: 1 },
    { id: 'grant_pending', source_kind: 'campaign_bonus', state: 'pending_policy', months: 3, starts_at: null, ends_at: null, anchor_at: null, version: 1 },
  ],
};

async function fixture(page: Page, options: { data?: unknown; anonymous?: boolean; delayFirst?: Promise<void> } = {}) {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([
    { name: 'provider_csrf', value: 'fixture-provider', domain: '127.0.0.1', path: '/' },
    { name: 'customer_csrf', value: 'fixture-customer', domain: '127.0.0.1', path: '/' },
  ]);
  let actor = options.anonymous ? '' : 'provider-a', reads = 0;
  const requests: { path: string; method: string }[] = [];
  page.on('request', request => { const path = new URL(request.url()).pathname; if (path.startsWith('/v1/')) requests.push({ path, method: request.method() }); });
  await page.route('**/v1/provider/profile', route => actor
    ? route.fulfill({ json: { id: actor, realm: 'provider', name: 'صاحب کسب‌وکار', phone: '+989120000000', version: 1, csrf_token: 'fixture-provider', memberships: [] } })
    : route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد حساب کسب‌وکار شو.', request_id: 'fixture' } }));
  await page.route('**/v1/provider/auth/refresh', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد حساب کسب‌وکار شو.', request_id: 'fixture' } }));
  await page.route('**/v1/provider/subscription', async route => {
    const owner = actor, first = ++reads === 1;
    if (first && options.delayFirst) await options.delayFirst;
    return route.fulfill({ contentType: 'application/json', body: JSON.stringify(owner === 'provider-a' ? options.data === undefined ? inactive : options.data : inactive) });
  });
  return { requests, revoke: () => { actor = ''; }, switchActor: () => { actor = 'provider-b'; }, reads: () => reads };
}

for (const width of [320, 1280]) for (const theme of ['light', 'dark'] as const) test(`subscription history is readable at ${width}px ${theme} without enabling purchase`, async ({ page }, info) => {
  await page.setViewportSize({ width, height: 900 });
  await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
  const { requests } = await fixture(page, { data: history });
  await page.goto('/provider/subscription/');
  await expect(page.locator('h1')).toHaveText('اشتراک من');
  await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
  await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
  await expect(page.locator('.subscription-access')).toContainText('دورهٔ ثبت‌شدهٔ کسب‌وکارت فعال است');
  await expect(page.locator('.subscription-records')).toHaveCount(2);
  await expect(page.locator('.subscription-history').first()).toContainText('۹۹۰٬۰۰۰ تومان');
  await expect(page.locator('.subscription-history').first()).toContainText('در حال بررسی نتیجهٔ پرداخت');
  await expect(page.locator('.subscription-history').last()).toContainText('هنوز فعال نشده');
  await expect(page.locator('main')).toContainText('به وقت تهران');
  for (const technical of ['integration_pending', 'pending_policy', 'private-policy-version', 'private-policy-gate']) await expect(page.locator('main')).not.toContainText(technical);
  await expect(page.getByRole('button', { name: /خرید|پرداخت/ })).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'مقایسهٔ طرح پایه و پرو', exact: true })).toHaveAttribute('href', '/pricing/');
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  await page.screenshot({ path: info.outputPath(`subscription-${width}-${theme}.png`), fullPage: true, animations: 'disabled' });
  expect(requests.some(request => request.path.includes('/customer/') || request.path.endsWith('/workspace'))).toBe(false);
  expect(requests.filter(request => request.method !== 'GET')).toEqual([]);
});

test('an empty inactive subscription has explicit empty histories and no publication enforcement claim', async ({ page }) => {
  await fixture(page);
  await page.goto('/provider/subscription/');
  await expect(page.locator('.subscription-access')).toContainText('طرح پایهٔ رایگان');
  await expect(page.locator('main')).toContainText('هنوز سفارشی برای این کسب‌وکار ثبت نشده است');
  await expect(page.locator('main')).toContainText('هنوز دورهٔ دسترسی ثبت نشده است');
  await expect(page.locator('main')).not.toContainText('صفحهٔ عمومی مسدود');
  await expect(page.getByRole('button', { name: /خرید|پرداخت/ })).toHaveCount(0);
});

test('a provider without a business can reach setup without fetching a workspace', async ({ page }) => {
  const { requests } = await fixture(page, { data: { ...inactive, business_id: '', status: 'no_business', admission_reason: 'no_business' } });
  await page.goto('/provider/subscription/');
  await expect(page.getByRole('link', { name: 'تکمیل اطلاعات کسب‌وکار', exact: true })).toHaveAttribute('href', '/provider/setup/');
  expect(requests.some(request => request.path.endsWith('/workspace'))).toBe(false);
});

test('stored active grants display past, future and current intervals using server time', async ({ page }) => {
  // A deliberately unrelated browser clock must not reclassify the server's
  // current interval. End equality is expired; start equality is current.
  await page.clock.install({ time: new Date('2040-01-01T00:00:00Z') });
  const grant = history.grants[0];
  await fixture(page, { data: { ...history, grants: [
    { ...grant, id: 'grant_ended', starts_at: '2026-10-14T12:00:00Z', ends_at: inactive.server_now },
    { ...grant, id: 'grant_future', starts_at: '2026-11-14T12:00:01Z', ends_at: '2027-02-14T12:00:00Z' },
    { ...grant, id: 'grant_current', starts_at: inactive.server_now },
  ] } });
  await page.goto('/provider/subscription/');
  await expect(page.locator('.subscription-history').last().locator('.subscription-status')).toHaveText(['پایان‌یافته', 'آغاز نشده', 'فعال']);
  await expect(page.locator('.subscription-access')).toContainText('دورهٔ ثبت‌شدهٔ کسب‌وکارت فعال است');
});

test('inconsistent effective expiry and incomplete active grant intervals fail closed', async ({ page }) => {
  await fixture(page);
  const grant = history.grants[0];
  for (const [name, data] of [
    ['effective access without an end', { ...history, effective_until: null }],
    ['effective access at its end boundary', { ...history, effective_until: inactive.server_now }],
    ['effective access with a past end', { ...history, effective_until: '2026-11-13T12:00:00Z' }],
    ['active grant without its start', { ...history, grants: [{ ...grant, starts_at: null }] }],
    ['active grant without its end', { ...history, grants: [{ ...grant, ends_at: null }] }],
    ['active grant with a reversed interval', { ...history, grants: [{ ...grant, starts_at: grant.ends_at, ends_at: grant.starts_at }] }],
  ] as const) await test.step(name, async () => {
    await page.route('**/v1/provider/subscription', route => route.fulfill({ json: data }));
    await page.goto('/provider/subscription/');
    await expect(page.locator('main').getByRole('alert')).toContainText('وضعیت اشتراک دریافت نشد');
    await expect(page.locator('.subscription-history')).toHaveCount(0);
    await expect(page.locator('.subscription-status[data-active=true]')).toHaveCount(0);
  });
});

test('loading and request failure stay distinct from an empty history and retry recovers', async ({ page }) => {
  await fixture(page);
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/subscription', async route => { await pending; return route.fulfill({ status: 503, json: { code: 'subscription.unavailable', message: 'وضعیت اشتراک موقتاً دریافت نشد.', request_id: 'fixture' } }); });
  await page.goto('/provider/subscription/');
  await expect(page.locator('.subscription-content').getByRole('status')).toContainText('در حال دریافت وضعیت اشتراک');
  await expect(page.locator('.subscription-history')).toHaveCount(0);
  release();
  await expect(page.locator('main').getByRole('alert')).toContainText('وضعیت اشتراک موقتاً دریافت نشد');
  await expect(page.locator('.subscription-history')).toHaveCount(0);
  await page.route('**/v1/provider/subscription', route => route.fulfill({ json: inactive }));
  await page.getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.locator('main')).toContainText('هنوز سفارشی برای این کسب‌وکار ثبت نشده است');
});

for (const data of [null, { ...inactive, effective: true }, { ...inactive, checkout_enabled: true }, { ...inactive, grants: null }]) test(`malformed snapshot ${JSON.stringify(data)} is not displayed as subscription history`, async ({ page }) => {
  await fixture(page, { data });
  await page.goto('/provider/subscription/');
  await expect(page.locator('main').getByRole('alert')).toContainText('وضعیت اشتراک دریافت نشد');
  await expect(page.locator('.subscription-history')).toHaveCount(0);
});

test('a customer cookie cannot authorize provider subscription access and login preserves the route', async ({ page }) => {
  const { requests } = await fixture(page, { anonymous: true });
  await page.goto('/provider/subscription/');
  await expect(page.getByRole('link', { name: 'ورود به حساب کسب‌وکار', exact: true })).toHaveAttribute('href', '/login/?realm=provider&next=%2Fprovider%2Fsubscription%2F');
  expect(requests.some(request => request.path === '/v1/provider/subscription' || request.path.includes('/customer/'))).toBe(false);
});

test('logout clears previously displayed subscription history', async ({ page }) => {
  const { revoke, requests } = await fixture(page, { data: history });
  await page.goto('/provider/subscription/');
  await expect(page.locator('main')).toContainText('order_previous_owner');
  revoke();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.getByRole('link', { name: 'ورود به حساب کسب‌وکار', exact: true })).toBeVisible();
  await expect(page.locator('main')).not.toContainText('order_previous_owner');
  expect(requests.some(request => request.path.includes('/customer/'))).toBe(false);
});

test('a late subscription read from the old account cannot replace the new account history', async ({ page }) => {
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  const { switchActor, reads } = await fixture(page, { data: history, delayFirst: pending });
  await page.goto('/provider/subscription/');
  await expect.poll(reads).toBe(1);
  switchActor();
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('barbers-session', { detail: { realm: 'provider' } })));
  await expect(page.locator('main')).toContainText('هنوز سفارشی برای این کسب‌وکار ثبت نشده است');
  release();
  await expect(page.locator('main')).not.toContainText('order_previous_owner');
});

test('stale paid Basic offers cannot initiate a new order', async ({ page }) => {
  const { requests } = await fixture(page, { data: { ...inactive, checkout_enabled: true, sales_enabled: true, admission_reason: 'ready' } });
  await page.route('**/v1/provider/subscription/offers', route => route.fulfill({ json: {
    items: [{ id: 'basic-1m', plan: 'basic', paid_months: 1, price_rial: '3300000' }],
  } }));
  await page.goto('/provider/subscription/');
  await expect(page.locator('.subscription-access')).toContainText('خرید آنلاین پرو فعلاً فعال نیست');
  expect(requests.some(request => request.path.endsWith('/subscription/offers'))).toBe(false);
  await expect(page.getByRole('button', { name: 'ارتقا به پرو' })).toHaveCount(0);
  expect(requests.filter(request => request.method !== 'GET')).toEqual([]);
});

test('historic Basic receipts and Pro receipts retain their original plan and amounts', async ({ page }) => {
  const previous = history.orders[1];
  await fixture(page, { data: { ...history, orders: [
    previous,
    { ...previous, id: 'pro-renewal', plan: 'pro', price_rial: '9900000', state: 'paid' },
  ] } });
  await page.goto('/provider/subscription/');
  const orders = page.locator('.subscription-history').first().getByRole('listitem');
  await expect(orders.nth(0)).toContainText('۱ ماه اشتراک پایه');
  await expect(orders.nth(0)).toContainText('۳۳۰٬۰۰۰ تومان');
  await expect(orders.nth(1)).toContainText('۱ ماه اشتراک پرو');
  await expect(orders.nth(1)).toContainText('۹۹۰٬۰۰۰ تومان');
});

const dynamicBasic={id:'basic-free',offer_revision:'basic-free-r1',plan:'basic',paid_months:0,price_rial:'0',base_price_rial:'0',display_name:'پایه',description:'رایگان',recommended:false,discount_percent:0,comparison_price_rial:'0',comparison_kind:'regular',monthly_equivalent_rial:'0',savings_rial:'0',sales_available:false};
const dynamicMonthly={...dynamicBasic,id:'pro-monthly',offer_revision:'pro-monthly-r1',plan:'pro',paid_months:1,price_rial:'9900000',base_price_rial:'9900000',display_name:'پرو ماهانه',description:'تعرفه',comparison_price_rial:'9900000',monthly_equivalent_rial:'9900000'};
const dynamicAnnual={...dynamicMonthly,id:'pro-annual',offer_revision:'pro-annual-r1',paid_months:12,price_rial:'60000000',base_price_rial:'60000000',display_name:'پرو سالانه',comparison_price_rial:'118800000',comparison_kind:'annualized_monthly',monthly_equivalent_rial:'5000000',savings_rial:'58800000',discount_percent:49,recommended:true};
async function quoteFixture(page:Page){
 const f=await fixture(page,{data:history});
 await page.route('**/v1/public/plans',route=>route.fulfill({json:{catalogue_version:'dynamic-pro-v1',sales_enabled:false,as_of:new Date().toISOString(),next_known_change_at:null,terms:[dynamicBasic,dynamicMonthly,dynamicAnnual]}}));
 return f;
}
const preview=(id:string)=>({state:'quoted',as_of:new Date().toISOString(),sales_available:false,offer:{id,offer_revision:id==='pro-annual'?'promo-winter-r1':'pro-monthly-r1',catalogue_version:'dynamic-pro-v1',base_revision:1,plan:'pro',paid_months:id==='pro-annual'?12:1,base_price_rial:id==='pro-annual'?'60000000':'9900000',price_rial:id==='pro-annual'?'3000000':'9900000',display_name:id==='pro-annual'?'پرو سالانه':'پرو ماهانه',description:'',recommended:id==='pro-annual',...(id==='pro-annual'?{promotion_label:'جشنواره اختصاصی',promotion_ends_at:new Date(Date.now()+3600000).toISOString()}:{})}});
test('authenticated read-only quote uses exact selected offer and keeps history',async({page},info)=>{
 await page.setViewportSize({width:320,height:900});const f=await quoteFixture(page);let queries:string[]=[];
 await page.route('**/v1/provider/subscription/quote?*',route=>{const u=new URL(route.request().url());queries.push(u.search);return route.fulfill({json:preview(u.searchParams.get('offer_id')!)});});
 await page.goto('/provider/subscription/');
 const panel=page.getByRole('region',{name:'قیمت اختصاصی حساب'});
 await panel.getByLabel('پیشنهاد اشتراک').selectOption('pro-annual');expect(queries).toEqual([]);
 await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect(panel).toContainText('۳۰۰٬۰۰۰ تومان');await expect(panel).toContainText('۶٬۰۰۰٬۰۰۰ تومان');await expect(panel).toContainText('فروش هنوز فعال نیست');
 expect(queries).toEqual(['?offer_id=pro-annual']);await expect(page.getByRole('heading',{name:'سفارش‌های اشتراک'})).toBeVisible();
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
 await expect(page.getByRole('button',{name:'ادامه به درگاه پرداخت'})).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
 await page.screenshot({path:info.outputPath('account-quote-320.png'),fullPage:true,animations:'disabled'});
});
test('late response for prior offer is ignored after selection changes',async({page})=>{
 await quoteFixture(page);let release!:()=>void;const hold=new Promise<void>(r=>release=r);let seen=0;
 await page.route('**/v1/provider/subscription/quote?*',async route=>{const id=new URL(route.request().url()).searchParams.get('offer_id')!;seen++;if(id==='pro-annual')await hold;try{await route.fulfill({json:preview(id)});}catch{/* cancelled read */}});
 await page.goto('/provider/subscription/');const panel=page.getByRole('region',{name:'قیمت اختصاصی حساب'});
 await panel.getByLabel('پیشنهاد اشتراک').selectOption('pro-annual');await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect.poll(()=>seen).toBe(1);
 await panel.getByLabel('پیشنهاد اشتراک').selectOption('pro-monthly');release();
 await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect(panel).toContainText('۹۹۰٬۰۰۰ تومان');await expect(panel).not.toContainText('جشنواره اختصاصی');expect(seen).toBe(2);
});
test('closed, unavailable and HTTP error quotes never enable payment',async({page})=>{
 const f=await quoteFixture(page);let n=0;
 await page.route('**/v1/provider/subscription/quote?*',route=>{n++;return n===3?route.fulfill({status:503,json:{code:'subscription.quote_unavailable',message:'آزمایش',request_id:'fixture'}}):route.fulfill({json:{state:n===1?'closed':'unavailable',as_of:new Date().toISOString(),offer:null,sales_available:false}});});
 await page.goto('/provider/subscription/');const panel=page.getByRole('region',{name:'قیمت اختصاصی حساب'});
 await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect(panel).toContainText('بررسی قیمت اختصاصی فعلاً بسته است.');
 await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect(panel).toContainText('این پیشنهاد در حال حاضر در دسترس نیست.');
 await panel.getByRole('button',{name:'بررسی قیمت اختصاصی'}).click();await expect(panel.getByRole('alert')).toBeVisible();expect(n).toBe(3);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
});

test('retired unknown attempt remains recoverable with sales closed and later denial', async ({page})=>{
 const f=await fixture(page);
 const stored={key:'retired-key-123',actor_id:'provider-a',body:{offer_id:'pro-retired'},possiblyCommitted:true,snapshot:{price_rial:'3000000',paid_months:12}};
 await page.addInitScript(saved=>{if(!sessionStorage.getItem('vaghty-pro-order:business-a'))sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify(saved));},stored);
 const writes:{body:unknown;key:string}[]=[];
 await page.route('**/v1/provider/subscription/purchase-receipt',route=>{
   writes.push({body:route.request().postDataJSON(),key:route.request().headers()['idempotency-key']});
   return route.fulfill({status:403,json:{code:'subscription.sales_disabled',message:'فروش بسته است.',request_id:'fixture'}});
 });
 await page.goto('/provider/subscription/');
 await expect(page.getByRole('button',{name:'بررسی همان سفارش'})).toBeEnabled();
 await expect(page.getByRole('complementary',{name:'خلاصهٔ سفارش'})).toContainText('۳۰۰٬۰۰۰ تومان');
 await expect(page.getByRole('complementary',{name:'خلاصهٔ سفارش'})).toContainText('۱۲ ماه');
 await expect(page.getByRole('radio')).toHaveCount(0);
 await page.getByRole('button',{name:'بررسی همان سفارش'}).click();
 await expect(page.getByRole('button',{name:'بررسی همان سفارش'})).toBeEnabled();
 expect(writes).toEqual([{body:stored.body,key:stored.key}]);
 expect(await page.evaluate(()=>JSON.parse(sessionStorage.getItem('vaghty-pro-order:business-a')!))).toEqual(stored);
 await expect(page.getByRole('button',{name:'ادامه به درگاه پرداخت'})).toHaveCount(0);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase-receipt')).toHaveLength(1);
});

test('actor-bound legacy unknown attempt is never converted to a current offer',async({page})=>{
 await fixture(page);
 await page.addInitScript(()=>sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify({key:'legacy-old-key',actor_id:'provider-a',body:{offer_id:'pro-3m-v1'}})));
 await page.goto('/provider/subscription/');
 await expect(page.getByRole('button',{name:'بررسی همان سفارش'})).toBeEnabled();
 await expect(page.getByText('مبلغ اصلی در دسترس نیست')).toBeVisible();
 await expect(page.getByText('مدت اصلی در دسترس نیست')).toBeVisible();
});
test('malformed durable purchase record blocks all new and recovery submissions',async({page})=>{
 const f=await fixture(page,{data:{...inactive,checkout_enabled:true,sales_enabled:true,admission_reason:'ready'}});
 await page.addInitScript(()=>sessionStorage.setItem('vaghty-pro-order:business-a','{malformed'));
 await page.goto('/provider/subscription/');
 await expect(page.getByText('اطلاعات سفارش قبلی قابل تأیید نیست.',{exact:false})).toBeVisible();
 await expect(page.getByRole('button',{name:'بررسی همان سفارش'})).toHaveCount(0);
 await expect(page.getByRole('button',{name:'ادامه به درگاه پرداخت'})).toHaveCount(0);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
});

test('dynamic pending attempt inquires its receipt only, retains original on missing',async({page})=>{
 const f=await fixture(page);
 const stored={key:'dynamic-key-123',actor_id:'provider-a',body:{offer_id:'pro-annual',offer_revision:'promo-season-r2',expected_price_rial:'3000000'},possiblyCommitted:true,snapshot:{price_rial:'3000000',paid_months:12}};
 await page.addInitScript(saved=>sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify(saved)),stored);
 await page.goto('/provider/subscription/');
 await page.route('**/v1/provider/subscription/purchase-receipt',route=>route.fulfill({json:{state:'missing'}}));
 await expect(page.getByRole('complementary',{name:'خلاصهٔ سفارش'})).toContainText('۳۰۰٬۰۰۰ تومان');
 await page.getByRole('button',{name:'بررسی همان سفارش'}).click();
 await expect(page.getByText('نتیجهٔ سفارش هنوز تأیید نشده است.',{exact:false})).toBeVisible();
 expect(await page.evaluate(()=>JSON.parse(sessionStorage.getItem('vaghty-pro-order:business-a')!))).toEqual(stored);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
});
for(const actor of ['provider-b'])test('unverified or foreign stored attempt stays blocked '+actor,async({page})=>{
 const f=await fixture(page);
 await page.addInitScript(actor_id=>sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify({key:'unknown-key-123',actor_id,body:{offer_id:'pro-retired'},snapshot:{price_rial:'3000000',paid_months:12}})),actor);
 await page.goto('/provider/subscription/');
 await expect(page.getByText('اطلاعات سفارش قبلی قابل تأیید نیست.',{exact:false})).toBeVisible();
 await expect(page.getByText('۳۰۰٬۰۰۰ تومان')).toHaveCount(0);
 await expect(page.getByRole('button',{name:'بررسی همان سفارش'})).toHaveCount(0);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
});

test('late successful recovery response from previous account never redirects or clears its marker',async({page})=>{
 const f=await fixture(page);
 const stored={key:'late-old-key-123',actor_id:'provider-a',body:{offer_id:'pro-retired'},possiblyCommitted:true,snapshot:{price_rial:'9900000',paid_months:1}};
 await page.addInitScript(saved=>sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify(saved)),stored);
 let release!:()=>void;
 const wait=new Promise<void>(resolve=>{release=resolve;});
 let requested=false;
 await page.route('**/v1/provider/subscription/purchase-receipt',async route=>{
  requested=true;await wait;
  await route.fulfill({json:{state:'committed',order_id:'order_old',payment_id:'payment_old'}}).catch(()=>{});
 });
 await page.goto('/provider/subscription/');
 await page.getByRole('button',{name:'بررسی همان سفارش'}).click();
 await expect.poll(()=>requested).toBe(true);
 f.switchActor();
 await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'provider'}})));
 await expect(page.getByText('اطلاعات سفارش قبلی قابل تأیید نیست.',{exact:false})).toBeVisible();
 release();
 await expect(page).toHaveURL(/\/provider\/subscription\//);
 expect(await page.evaluate(()=>JSON.parse(sessionStorage.getItem('vaghty-pro-order:business-a')!))).toEqual(stored);
 await expect(page.getByRole('link',{name:'مشاهدهٔ وضعیت پرداخت همین سفارش'})).toHaveCount(0);
});

test('actorless old receipt can be checked without showing unverified amount or creating a purchase',async({page})=>{
 const f=await fixture(page);
 const stored={key:'unknown-key-123',body:{offer_id:'pro-retired'},snapshot:{price_rial:'3000000',paid_months:12}};
 await page.addInitScript(saved=>sessionStorage.setItem('vaghty-pro-order:business-a',JSON.stringify(saved)),stored);
 await page.route('**/v1/provider/subscription/purchase-receipt',route=>route.fulfill({json:{state:'missing'}}));
 await page.goto('/provider/subscription/');
 await expect(page.getByText('۳۰۰٬۰۰۰ تومان')).toHaveCount(0);
 await page.getByRole('button',{name:'بررسی همان سفارش'}).click();
 await expect(page.getByText('نتیجهٔ سفارش هنوز تأیید نشده است.',{exact:false})).toBeVisible();
 expect(await page.evaluate(()=>JSON.parse(sessionStorage.getItem('vaghty-pro-order:business-a')!))).toEqual(stored);
 expect(f.requests.filter(r=>r.path==='/v1/provider/subscription/purchase')).toEqual([]);
});
