import { test, expect, type Page } from '@playwright/test';
import { premiumFixture, workspace } from './helpers/premium-fixture';

const now = '2026-12-03T11:00:00Z';
const expires = '2027-03-03T08:30:00Z';
const catalogue = {
  catalogue_version: 'basic-pro-2026-12-03-v1', sales_enabled: true,
  terms: [{ id: 'basic-free', plan: 'basic', paid_months: 0, price_rial: '0' },
    ...[1, 3, 6, 9, 12, 24].map(months => ({ id: `pro-${months}m-v1`, plan: 'pro', paid_months: months, price_rial: String(months * 9_900_000) }))],
};
const inactive = {
  server_now: now, business_id: workspace.id, status: 'inactive', plan: 'basic', pro_until: null,
  sales_enabled: true, checkout_enabled: true, admission_reason: 'ready',
  policy_version: 'current', policy_pending: [], effective: false, effective_until: null, orders: [], grants: [],
};
const order = {
  id: 'ord_pro_fixture', payment_id: 'pay_pro_fixture', plan: 'pro', paid_months: 3, price_rial: '29700000',
  granted_bonus_months: 0, state: 'paid', version: 1, created_at: now,
};
const payment = {
  id: order.payment_id, purpose: 'subscription', amount_rial: '29700000', booking_id: '', subscription_order_id: order.id,
  redirect_url: '', state: 'paid', simulated: true, created_at: now,
};

async function fixture(page: Page, options: { anonymous?: boolean; onboarding?: boolean; loseResponse?: boolean; paymentState?: string; pastBasic?: boolean } = {}) {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { configurable: true, get: () => true }));
  await premiumFixture(page);
  await page.context().addCookies([{ name: 'provider_csrf', value: 'pro-fixture', domain: '127.0.0.1', path: '/' }]);
  let auth = !options.anonymous, setup = !options.onboarding, received = false, responseLost = false;
  const authDenied = { status: 401, json: { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'fixture' } };
  const writes: { body: unknown; key: string }[] = [];
  const legacy: string[] = [];
  const inquiries: {body:unknown;key:string}[]=[];
  const profile = { id: 'pro_owner_fixture', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'pro-fixture', memberships: [], test_mode: true };
  await page.route('**/v1/provider/profile', route => route.fulfill(auth ? { json: profile } : authDenied));
  await page.route('**/v1/provider/auth/refresh', route => route.fulfill(authDenied));
  await page.route('**/v1/provider/auth/otp/request', route => route.fulfill({ json: {
    challenge_id: 'otp_fixture', expires_at: new Date(Date.now() + 180_000).toISOString(),
    resend_at: new Date(Date.now() + 30_000).toISOString(), test_mode: true,
  } }));
  await page.route('**/v1/provider/auth/otp/verify', route => { auth = true; return route.fulfill({ json: profile }); });
  await page.route('**/v1/provider/referral', route => { legacy.push(route.request().method()); return route.abort(); });
  await page.route('**/v1/public/plans', route => route.fulfill({ json: catalogue }));
  await page.route('**/v1/public/plans/referral?*', route => route.fulfill({ json: {
    valid: new URL(route.request().url()).searchParams.get('code') === 'partner-ard',
  } }));
  await page.route('**/v1/provider/workspace', route => {
    if (route.request().method() === 'POST') { setup = true; return route.fulfill({ json: workspace }); }
    return route.fulfill({ json: setup ? workspace : {
      id: '', username: '', version: 1, published: false,
      document: { name: '', owner_name: '', address: '', neighborhood: '', bio: '', services: [], week: [], exceptions: [] },
    } });
  });
  await page.route('**/v1/provider/subscription', route => route.fulfill({ json: !setup ? {
    ...inactive, status: 'no_business', business_id: '', checkout_enabled: false, admission_reason: 'no_business',
  } : received || options.pastBasic ? {
    ...inactive, status: 'active', plan: 'pro', pro_until: expires, effective_until: expires, effective: true,
    orders: [{ ...order, plan: options.pastBasic ? 'basic' : 'pro' }],
  } : inactive }));
  await page.route('**/v1/provider/subscription/purchase', route => {
    writes.push({ body: route.request().postDataJSON(), key: route.request().headers()['idempotency-key'] });
    received = true;
    if (options.loseResponse && !responseLost) { responseLost = true; return route.abort(); }
    return route.fulfill({ json: { order_id: order.id, payment_id: order.payment_id } });
  });
  await page.route('**/v1/provider/subscription/purchase-receipt',route=>{
    inquiries.push({body:route.request().postDataJSON(),key:route.request().headers()['idempotency-key']});
    return route.fulfill({json:received?{state:'committed',order_id:order.id,payment_id:order.payment_id}:{state:'missing'}});
  });
  await page.route('**/v1/provider/payments/' + order.payment_id, route => route.fulfill({ json: { ...payment, state: options.paymentState ?? payment.state } }));
  return { writes, legacy, inquiries };
}

for (const width of [320, 768]) {
  test(`invite checkout at ${width}px has six terms, no manual input, and verified Pro receipt`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: width === 320 ? 'dark' : 'light' });
    const data = await fixture(page);
    await page.goto('/pricing/?ref=partner-ard');
    await page.getByRole('link', { name: 'انتخاب مدت و خرید پرو' }).click();
    await expect(page).toHaveURL(/\/provider\/subscription\/\?offer=pro-1m-v1&ref=partner-ard$/);
    await expect(page.getByText('معرفی از لینک دعوت اعمال شد.')).toBeVisible();
    await expect(page.getByRole('link', { name: 'مقایسهٔ طرح پایه و پرو' })).toHaveAttribute('href', '/pricing/?ref=partner-ard');
    await expect(page.getByRole('radio')).toHaveCount(6);
    await expect(page.locator('#subscription-referral-code')).toHaveCount(0);
    await page.getByRole('radio', { name: /^۳ ماه/ }).check();
    await expect(page.getByRole('complementary', { name: 'خلاصهٔ سفارش' })).toContainText('۲٬۹۷۰٬۰۰۰ تومان');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
    await page.screenshot({ path: info.outputPath('pro-checkout.png'), fullPage: true, animations: 'disabled' });
    await page.getByRole('button', { name: 'ادامه به درگاه پرداخت' }).click();
    await expect(page).toHaveURL(/\/payment\/\?realm=provider&id=pay_pro_fixture/);
    await expect(page.getByRole('heading', { name: 'اشتراک پرو فعاله' })).toBeVisible();
    await expect(page.locator('.pro-receipt')).toContainText('۱۰۰ اعتبار پیامک در هر ماه فعال');
    await expect(page.locator('.pro-receipt')).toContainText('brand.vaghty.com');
    await expect(page.locator('.pro-receipt time')).toHaveAttribute('datetime', expires);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
    await page.screenshot({ path: info.outputPath('pro-receipt.png'), fullPage: true, animations: 'disabled' });
    expect(data.writes).toEqual([{ body: { offer_id: 'pro-3m-v1', invite_code: 'partner-ard' }, key: expect.any(String) }]);
  });
}

test('pricing invite remains through OTP and setup without signup attribution', async ({ page }) => {
  const data = await fixture(page, { anonymous: true, onboarding: true });
  await page.goto('/pricing/?ref=partner-ard');
  await page.getByRole('link', { name: 'انتخاب مدت و خرید پرو' }).click();
  await expect(page).toHaveURL(/\/provider\/subscription\/\?offer=pro-1m-v1&ref=partner-ard$/);
  await page.getByRole('link', { name: 'ورود به حساب کسب‌وکار' }).click();
  await page.getByLabel('شمارهٔ موبایل').fill('09121234567');
  await page.getByRole('button', { name: 'دریافت کد ورود' }).click();
  await page.getByLabel('کد شش‌رقمی').fill('123456');

  await expect(page).toHaveURL(/\/provider\/subscription\/\?offer=pro-1m-v1&ref=partner-ard$/);
  await page.getByRole('link', { name: 'تکمیل اطلاعات کسب‌وکار' }).click();
  await expect(page).toHaveURL(/\/provider\/setup\/\?offer=pro-1m-v1&ref=partner-ard&return=pro$/);
  await page.getByLabel('نام آرایشگاه (ضروری)', { exact: true }).fill('آرایشگاه آراد');
  await page.getByLabel('شهر و محله (ضروری)').fill('تهران، یوسف‌آباد');
  await page.getByLabel('آدرس دقیق (ضروری)').fill('خیابان اول، پلاک ۱۲');
  await page.getByRole('button', { name: 'ادامه', exact: true }).click();
  await page.getByRole('link', { name: 'ادامهٔ خرید پرو' }).click();
  await expect(page.getByText('معرفی از لینک دعوت اعمال شد.')).toBeVisible();
  expect(data.legacy).toEqual([]);
  expect(data.writes).toEqual([]);
});

test('pricing does not silently forward malformed or duplicate referral parameters', async ({ page }) => {
  const data = await fixture(page);
  await page.goto('/pricing/?ref=partner-ard&ref=another-partner');
  await expect(page.getByText('این لینک دعوت معتبر نیست. می‌توانی بدون آن ادامه بدهی.')).toBeVisible();
  await page.getByRole('link', { name: 'ادامهٔ خرید پرو بدون لینک دعوت' }).click();
  await expect(page).toHaveURL(/\/provider\/subscription\/\?offer=pro-1m-v1$/);
  await expect(page.getByText('معرفی از لینک دعوت اعمال شد.')).toHaveCount(0);
  expect(data.writes).toEqual([]);
});

test('invalid link can be discarded; manual code and exact attempt survive lost response and reload', async ({ page }) => {
  const data = await fixture(page, { loseResponse: true, paymentState: 'failed' });
  await page.goto('/provider/subscription/?offer=pro-3m-v1&ref=bad-partner');
  await expect(page.getByText('این لینک دعوت معتبر یا فعال نیست.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'ادامه به درگاه پرداخت' })).toBeDisabled();
  await page.getByRole('button', { name: 'ادامه بدون لینک دعوت' }).click();
  await page.getByText('کد معرفی دارم', { exact: false }).click();
  await page.getByLabel('کد معرفی', { exact: true }).fill('Partner-ARD');
  await page.getByRole('button', { name: 'ادامه به درگاه پرداخت' }).click();
  await expect(page.getByRole('button', { name: 'بررسی همان سفارش' })).toBeEnabled();
  page.once('dialog', dialog => void dialog.accept());
  await page.reload();
  await page.getByRole('button', { name: 'بررسی همان سفارش' }).click();
  await expect(page.locator('.money-payment')).toContainText('این پرداخت تأیید نشد.');
  await expect(page.locator('.pro-receipt')).toHaveCount(0);
  expect(data.writes).toHaveLength(1);
  expect(data.writes[0]).toEqual({ body: { offer_id: 'pro-3m-v1', referral_code: 'partner-ard' }, key: expect.any(String) });
  expect(data.inquiries).toEqual([data.writes[0]]);
  expect(new URL(page.url()).searchParams.has("start")).toBe(false);
});

test('paid historical Basic does not assert Pro activation from another grant or URL', async ({ page }) => {
  await fixture(page, { pastBasic: true });
  await page.goto('/payment/?realm=provider&id=pay_pro_fixture&activated=1');
  await expect(page.locator('.money-payment')).toContainText('پرداخت اشتراک تأیید شد');
  await expect(page.locator('.pro-receipt')).toHaveCount(0);
});

test('checkout launches only the approved Vandar origin and browser Back does not relaunch it', async ({ page }) => {
  const data = await fixture(page);
  const gatewayURL = 'https://ipg.vandar.io/v4/pro-fixture';
  let verified = false, gatewayVisits = 0;
  await page.route('**/v1/provider/payments/' + order.payment_id, route => route.fulfill({ json: {
    ...payment, state: verified ? 'paid' : 'ready', simulated: false, redirect_url: verified ? '' : gatewayURL,
  } }));
  // Intercept the merchant hostname; this test never opens a real PSP request.
  await page.route(gatewayURL, route => {
    gatewayVisits++;
    return route.fulfill({ contentType: 'text/html', body: '<title>Vandar fixture</title><p>Fixture checkout</p>' });
  });
  await page.goto('/provider/subscription/?offer=pro-3m-v1');
  await page.getByRole('button', { name: 'ادامه به درگاه پرداخت' }).click();
  await expect(page).toHaveURL(gatewayURL);
  verified = true;
  await page.goBack();
  await expect(page).toHaveURL(/\/payment\/\?realm=provider&id=pay_pro_fixture$/);
  await expect(page.getByRole('heading', { name: 'اشتراک پرو فعاله' })).toBeVisible();
  expect(gatewayVisits).toBe(1);
  expect(data.writes).toEqual([{ body: { offer_id: 'pro-3m-v1' }, key: expect.any(String) }]);
});

for (const [reason, patch] of Object.entries({
  inactive: { status: 'inactive' },
  ineffective: { effective: false },
  expired: { effective_until: now },
  wrongPayment: { orders: [{ ...order, payment_id: 'pay_other' }] },
  wrongAmount: { orders: [{ ...order, price_rial: '1' }] },
})) {
  test('paid receipt checks access without rebilling after ' + reason, async ({ page }) => {
    const data = await fixture(page);
    let restored = false;
    await page.route('**/v1/provider/subscription', route => route.fulfill({ json: {
      ...inactive, plan: 'pro', status: 'active', effective: true, effective_until: expires,
      pro_until: expires, orders: [order], ...(restored ? {} : patch),
    } }));
    await page.goto('/payment/?realm=provider&id=pay_pro_fixture&activated=1');
    const retry = page.getByRole('button', { name: 'بررسی دوبارهٔ دسترسی' });
    await expect(retry).toBeVisible();
    await expect(page.getByRole('heading', { name: 'پرداخت اشتراک تأیید شد' })).toBeVisible();
    await expect(page.locator('.pro-receipt')).toHaveCount(0);
    restored = true;
    await retry.click();
    await expect(page.getByRole('heading', { name: 'اشتراک پرو فعاله' })).toBeVisible();
    expect(data.writes).toEqual([]);
  });
}

test('missing deferred checkout chunk fails closed without sending a purchase',async({page})=>{
 const f=await fixture(page);
 await page.route(/\/_next\/static\/chunks\/pro-preview[^/]*\.js(?:\?.*)?$/,route=>route.abort());
 await page.goto('/provider/subscription/?join=pro');
 await expect(page.getByText('بررسی سفارش قابل دریافت نیست. صفحه را دوباره باز کن.')).toBeVisible();
 expect(f.writes).toEqual([]);
});
