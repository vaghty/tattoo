import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

// Synthetic API fixtures and intercepted static exports only; no app process,
// subscription, payment, promotion activation or external request is created.
const catalogue = {
  catalogue_version: 'basic-pro-2026-11-21-v1', sales_enabled: false,
  terms: [
    { id: 'basic-free', plan: 'basic', paid_months: 0, price_rial: '0' },
    { id: 'pro-monthly-v1', plan: 'pro', paid_months: 1, price_rial: '9900000' },
  ],
};

async function fixture(page: Page, options: { enterprise?: boolean; loseWithdrawal?: boolean; anonymous?: boolean } = {}) {
  // Container networking is disabled; these intercepted fixtures model a
  // connected client so intentional preference writes reach their fixture.
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([{ name: 'provider_csrf', value: 'fixture', domain: '127.0.0.1', path: '/' }]);
  if (options.anonymous) await page.route('**/v1/**', route => route.fulfill({ status: 401, json: { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'fixture' } }));
  await page.route('**/v1/public/plans', route => route.fulfill({ json: catalogue }));
  const interests: Record<string, boolean> = { pro: false, enterprise: options.enterprise ?? false };
  const writes: { plan: string; interested: boolean; key: string; csrf: string }[] = [];
  let lost = false;
  if (!options.anonymous) await page.route('**/v1/provider/plan-interest**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname;
    if (request.method() === 'GET') return route.fulfill({ json: { items: Object.entries(interests).map(([plan, interested]) => ({ plan, interested, updated_at: null })) } });
    const plan = path.split('/').at(-1)!;
    const { interested } = request.postDataJSON();
    writes.push({ plan, interested, key: request.headers()['idempotency-key'], csrf: request.headers()['x-csrf-token'] });
    interests[plan] = interested;
    if (options.loseWithdrawal && plan === 'enterprise' && !lost) { lost = true; return route.abort(); }
    return route.fulfill({ json: { plan, interested, updated_at: '2026-11-14T12:00:00Z' } });
  });
  return { writes };
}

for (const width of [320, 1280]) for (const theme of ['light', 'dark'] as const) {
  test(`Basic catalogue is readable and purchase remains unavailable at ${width}px ${theme}`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
    const { writes } = await fixture(page);
    const purchaseWrites: string[] = [];
    page.on('request', request => { if (request.method() !== 'GET' && /\/v1\/(?:public\/plans|.*(?:subscriptions|payments|checkout|purchases))/.test(request.url())) purchaseWrites.push(request.url()); });
    await page.goto('/pricing/');
    await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
    await expect(page.locator('.mkt-term')).toHaveCount(2);
    await expect(page.locator('.mkt-term-price')).toHaveText(['رایگان', '۹۹۰٬۰۰۰ تومان در ماه']);
    await expect(page.locator('.mkt-term h3')).toHaveText(['پایه', 'پرو']);
    await expect(page.locator('.mkt-term').last()).toContainText('خرید آنلاین پرو فعلاً فعال نیست');
    await expect(page.locator('.mkt-term').last().getByRole('link')).toHaveAttribute('href', '/provider/subscription/');
    await page.evaluate(() => document.fonts.ready);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
    await page.screenshot({ path: info.outputPath(`pricing-${width}-${theme}.png`), fullPage: true, animations: 'disabled' });
    expect(purchaseWrites).toEqual([]); expect(writes).toEqual([]);
  });
}

test('catalogue loading and failure do not show invented prices and retry reads the API again', async ({ page }) => {
  await fixture(page);
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/public/plans', async route => { await pending; return route.fulfill({ status: 503, json: { code: 'plans.unavailable', message: 'تعرفه‌ها موقتاً در دسترس نیستند.', request_id: 'fixture' } }); });
  await page.goto('/pricing/');
  await expect(page.locator('.mkt-catalogue').getByRole('status')).toContainText('در حال دریافت تعرفه‌های اشتراک');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  release();
  await expect(page.locator('.mkt-catalogue').getByRole('alert')).toContainText('تعرفه‌ها موقتاً در دسترس نیستند');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  await page.route('**/v1/public/plans', route => route.fulfill({ json: catalogue }));
  await page.locator('.mkt-catalogue').getByRole('button', { name: 'تلاش دوباره', exact: true }).click();
  await expect(page.locator('.mkt-term')).toHaveCount(2);
  await expect(page.locator('.mkt-catalogue')).toHaveAttribute('aria-busy', 'false');
});

for (const [name, invalid] of [
  ['null response', null],
  ['missing period', { ...catalogue, terms: catalogue.terms.slice(1) }],
  ['duplicate identifiers', { ...catalogue, terms: catalogue.terms.map(term => ({ ...term, id: 'duplicate' })) }],
  ['invalid amount', { ...catalogue, terms: catalogue.terms.map(term => ({ ...term, price_rial: '-10' })) }],
  ['unsupported sale activation', { ...catalogue, sales_enabled: true }],
  ['retired Basic offer', { ...catalogue, terms: [catalogue.terms[0], { id: 'basic-1m', plan: 'basic', paid_months: 1, price_rial: '3300000' }] }],
] as const) test(`a ${name} fails closed without purchasable terms`, async ({ page }) => {
  await fixture(page);
  await page.route('**/v1/public/plans', route => route.fulfill({ contentType: 'application/json', body: JSON.stringify(invalid) }));
  await page.goto('/pricing/');
  await expect(page.locator('.mkt-catalogue').getByRole('alert')).toContainText('تعرفه‌ها دریافت نشدند');
  await expect(page.locator('.mkt-term')).toHaveCount(0);
  await expect(page.locator('.mkt-catalogue').getByRole('button', { name: 'تلاش دوباره', exact: true })).toBeEnabled();
});

test('legacy Enterprise withdrawal retains its original command after a lost response and restores focus', async ({ page }) => {
  const { writes } = await fixture(page, { enterprise: true, loseWithdrawal: true });
  await page.goto('/pricing/?plan=enterprise');
  const legacy = page.locator('#enterprise');
  await expect(legacy).toHaveAttribute('open', '');
  await expect(legacy.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true })).toBeFocused();
  expect(writes).toEqual([]);
  await legacy.getByRole('button', { name: 'لغو علاقه‌مندی', exact: true }).click();
  await expect(legacy.getByRole('alert')).toContainText('نتیجهٔ درخواست روشن نیست');
  await legacy.getByRole('button', { name: 'بررسی نتیجهٔ درخواست', exact: true }).click();
  await expect(legacy.getByRole('status')).toContainText('لغو شد');
  await expect(legacy.getByRole('status')).toBeFocused();
  await expect(legacy.getByRole('button', { name: 'ثبت علاقه‌مندی', exact: true })).toHaveCount(0);
  expect(writes).toHaveLength(2); expect(writes[1]).toEqual(writes[0]);
  expect(writes[0]).toMatchObject({ plan: 'enterprise', interested: false, csrf: 'fixture' });
  expect(writes[0].key).toBeTruthy();
  await page.reload();
  await expect(legacy).toContainText('علاقه‌مندی فعالی برای این طرح نداری');
  await expect(legacy.getByRole('button')).toHaveCount(0);
});

test('an anonymous visitor can reach legacy preference management without registering interest', async ({ page }) => {
  await fixture(page, { anonymous: true });
  const writes: string[] = [];
  page.on('request', request => { if (request.method() !== 'GET' && request.url().includes('/plan-interest')) writes.push(request.url()); });
  await page.goto('/pricing/');
  const legacy = page.locator('#enterprise');
  await legacy.locator('summary').click();
  await expect(legacy.getByRole('link', { name: 'ورود برای مدیریت علاقه‌مندی', exact: true })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Denterprise');
  await page.locator('#pro summary').click();
  await expect(page.locator('#pro').getByRole('link', { name: 'ورود برای مدیریت علاقه‌مندی', exact: true })).toHaveAttribute('href', '/login/?next=%2Fpricing%2F%3Fplan%3Dpro');
  expect(writes).toEqual([]);
});

const basicDynamic={id:'basic-free',offer_revision:'basic-free-r1',plan:'basic',paid_months:0,price_rial:'0',base_price_rial:'0',comparison_price_rial:'0',comparison_kind:'regular',display_name:'پایه',description:'رایگان',recommended:false,discount_percent:0,monthly_equivalent_rial:'0',savings_rial:'0',sales_available:false};
const monthDynamic={...basicDynamic,id:'pro-monthly',offer_revision:'pro-monthly-r1',plan:'pro',paid_months:1,price_rial:'9900000',base_price_rial:'9900000',comparison_price_rial:'9900000',display_name:'پرو ماهانه',description:'تمام امکانات پرو',monthly_equivalent_rial:'9900000',sales_available:true};
const yearDynamic={...monthDynamic,id:'pro-annual',offer_revision:'pro-annual-r1',paid_months:12,price_rial:'60000000',base_price_rial:'60000000',comparison_price_rial:'118800000',comparison_kind:'annualized_monthly',display_name:'پرو سالانه',monthly_equivalent_rial:'5000000',discount_percent:49,savings_rial:'58800000',recommended:true};
for(const width of [320,1280]) test(`dynamic catalogue at ${width}px reflects live server values, no new purchase`,async({page},info)=>{
 await page.setViewportSize({width,height:900}); await fixture(page);
 let terms=[basicDynamic,monthDynamic,yearDynamic]; const writes:string[]=[];
 page.on('request',r=>{if(r.method()!=='GET'&&/\/v1\/provider\/subscription\/purchase/.test(r.url()))writes.push(r.url())});
 await page.route('**/v1/public/plans',route=>route.fulfill({json:{catalogue_version:'dynamic-pro-v1',sales_enabled:true,as_of:new Date().toISOString(),next_known_change_at:null,terms}}));
 await page.goto('/pricing/'); const cards=page.locator('.pro-comparison-dynamic .mkt-term');
 await expect(cards).toHaveCount(3); await expect(cards.nth(1)).toContainText('۹۹۰٬۰۰۰ تومان'); await expect(cards.nth(1)).not.toContainText('رایگان');
 await expect(cards.nth(2)).toContainText('۴۹٪ تخفیف'); await expect(cards.nth(2)).toContainText('۶٬۰۰۰٬۰۰۰ تومان'); await expect(cards.nth(2)).toContainText('۵۰۰٬۰۰۰ تومان'); await expect(cards.nth(2)).toContainText('۵٬۸۸۰٬۰۰۰ تومان');
 await expect(cards.nth(2)).toHaveClass(/pro-plan-featured/); await expect(page.getByRole('link',{name:'انتخاب مدت و خرید پرو'})).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
 await page.screenshot({path:info.outputPath(`dynamic-pricing-${width}.png`),fullPage:true,animations:'disabled'});
 terms=[basicDynamic,{...monthDynamic,offer_revision:'pro-monthly-r2',price_rial:'7900000',base_price_rial:'7900000',comparison_price_rial:'7900000',monthly_equivalent_rial:'7900000'},yearDynamic];
 await page.evaluate(()=>window.dispatchEvent(new Event('focus'))); await expect(cards.nth(1)).toContainText('۷۹۰٬۰۰۰ تومان');
 await page.goto('/landing/'); await expect(page.locator('.mkt-current-prices')).toContainText('۷۹۰٬۰۰۰ تومان');
 terms=[basicDynamic]; await page.goto('/pricing/'); await expect(cards).toHaveCount(1); await expect(page.getByText('در حال حاضر طرح پرو برای عرضه وجود ندارد.')).toBeVisible(); expect(writes).toEqual([]);
});
test('closed dynamic catalogue displays terms without admission',async({page})=>{
 await fixture(page);await page.route('**/v1/public/plans',route=>route.fulfill({json:{catalogue_version:'dynamic-pro-v1',sales_enabled:false,as_of:new Date().toISOString(),next_known_change_at:null,terms:[basicDynamic,{...monthDynamic,sales_available:false},{...yearDynamic,sales_available:false}]}}));await page.goto('/pricing/');await expect(page.locator('.pro-comparison-dynamic .mkt-term')).toHaveCount(3);await expect(page.getByText('خرید آنلاین پرو فعلاً فعال نیست.',{exact:true})).toHaveCount(2);await expect(page.getByRole('link',{name:'انتخاب مدت و خرید پرو'})).toHaveCount(0);
});

test("authoritative published boundary refreshes despite skewed browser wall clock",async({page})=>{
 await fixture(page);
 await page.addInitScript(()=>{const actual=Date.now.bind(Date);Date.now=()=>actual()+7*86400000;});
 let reads=0;let boundary=0;
 const newMonth={...monthDynamic,offer_revision:"pro-monthly-r2",price_rial:"7900000",base_price_rial:"7900000",comparison_price_rial:"7900000",monthly_equivalent_rial:"7900000",sales_available:false};
 await page.route("**/v1/public/plans",route=>{
  const now=Date.now();reads++;if(!boundary)boundary=now+2500;
  const before=now<boundary;
  return route.fulfill({json:{catalogue_version:"dynamic-pro-v1",sales_enabled:false,as_of:new Date(now).toISOString(),next_known_change_at:before?new Date(boundary).toISOString():null,terms:[basicDynamic,before?{...monthDynamic,sales_available:false}:newMonth]}});
 });
 await page.goto("/pricing/");
 const cards=page.locator(".pro-comparison-dynamic .mkt-term");
 await expect(cards.nth(1)).toContainText("۹۹۰٬۰۰۰ تومان");
 await expect(cards.nth(1)).toContainText("۷۹۰٬۰۰۰ تومان",{timeout:8000});
 expect(reads).toBeGreaterThanOrEqual(2);
});

test('missing optional landing price chunk leaves page usable and never displays stale price',async({page})=>{
 const f=await fixture(page);
 await page.route(/\/_next\/static\/chunks\/pro-preview[^/]*\.js(?:\?.*)?$/,route=>route.abort());
 await page.goto('/landing/');
 await expect(page.getByText('تعرفه‌های فعلی قابل دریافت نیست. دوباره تلاش کن.')).toBeVisible();
 await expect(page.getByRole('main')).toBeVisible();
 await expect(page.locator('a[href="/pricing/"]').first()).toBeVisible();
 expect(f.writes).toEqual([]);
});
