import { test, expect, type Page } from '@playwright/test';
import { premiumFixture } from './helpers/premium-fixture';

const profile = {
  id: 'provider-otp-fixture', realm: 'provider', name: 'آراد گرامی',
  phone: '+989121234567', version: 1, csrf_token: 'fixture', memberships: [],
};
const oauthPath = '/login/?next=%2Fprovider%2Fsetup%2F';
const challenge = (id: string) => ({
  challenge_id: id, expires_at: new Date(Date.now() + 120_000).toISOString(),
  resend_at: new Date(Date.now() - 1_000).toISOString(), test_mode: false,
});

type Harness = { calls: number; signals: AbortSignal[]; resolve: ((value: {code: string}) => void)[] };
type OTPWindow = Window & { fixtureOTP: Harness };

async function fixture(page: Page, webOTP = false, lostVerificationPhone?: string) {
  await page.addInitScript({ content: `
    Object.defineProperty(navigator, 'onLine', {get: () => true});
    ${webOTP ? `
    window.fixtureOTP = {calls: 0, signals: [], resolve: []};
    Object.defineProperty(window, 'OTPCredential', {value: function(){}, configurable: true});
    Object.defineProperty(navigator, 'credentials', {value:{get: ({signal}) => {
      window.fixtureOTP.calls++;
      window.fixtureOTP.signals.push(signal);
      return new Promise(resolve => window.fixtureOTP.resolve.push(resolve));
    }}, configurable: true});
    ` : "delete window.OTPCredential;"}
  ` });
  await premiumFixture(page);
  const attempts: Array<{challenge_id: string; code: string}> = [];
  let auth = false, started = 0;
  let beforeResponse: ((i: number) => Promise<void>) | undefined;
  const denied = { status: 401, json: { code: 'auth.session_expired', message: 'وارد شو.', request_id: 'fixture' } };
  await page.route('**/v1/provider/profile', route => route.fulfill(auth ? { json: { ...profile, phone: lostVerificationPhone ?? profile.phone } } : denied));
  await page.route('**/v1/provider/auth/refresh', route => route.fulfill(denied));
  await page.route('**/v1/provider/auth/otp/request', async route => {
    const i = ++started;
    await beforeResponse?.(i);
    await route.fulfill({ json: challenge('challenge-' + i) });
  });
  await page.route('**/v1/provider/auth/otp/verify', async route => {
    const body = route.request().postDataJSON();
    attempts.push(body);
    auth = body.code === '012345';
    if (auth) return lostVerificationPhone ? route.abort() : route.fulfill({ json: profile });
    await route.fulfill({
      status: 401, json: { code: 'auth.invalid_otp', message: 'کد درست نیست.', request_id: 'fixture' },
    });
  });
  const start = async () => {
    await page.goto(oauthPath);
    await page.getByLabel('شمارهٔ موبایل').fill('09121234567');
    await page.getByRole('button', { name: 'دریافت کد ورود' }).click();
  };
  return { attempts, start, before: (callback: (i: number) => Promise<void>) => { beforeResponse = callback; } };
}

test('numeric input with Persian and Arabic digits verifies once at six, including a leading zero', async ({page}) => {
  let printed=false;
  page.on('console',message=>{if(/012345|۰١-۲۳۴ ۵/.test(message.text()))printed=true});
  await page.addInitScript(()=>{
    const write=Storage.prototype.setItem;
    Storage.prototype.setItem=function(key,value){
      if(/012345|۰١-۲۳۴ ۵/.test(key+value))window.name='unexpected-otp-write';
      write.call(this,key,value);
    };
  });
  const f = await fixture(page);
  await f.start();
  const code = page.getByLabel('کد شش‌رقمی');
  await expect(code).toHaveAttribute('autocomplete','one-time-code');
  await expect(code).toHaveAttribute('inputmode','numeric');
  await code.fill('۰١-۲۳');
  expect(f.attempts).toEqual([]);
  await code.fill('۰١-۲۳۴ ۵');
  await expect(page).toHaveURL(/\/provider\/setup\/$/);
  expect(f.attempts).toEqual([{challenge_id:'challenge-1',code:'012345'}]);
  expect(printed).toBe(false);
  expect(await page.evaluate(()=>window.name)).not.toBe('unexpected-otp-write');
  expect(await page.evaluate(()=>/012345|۰١-۲۳۴ ۵/.test(JSON.stringify([sessionStorage,localStorage])))).toBe(false);
});

test('a rejected code is not retried automatically; manual retry and editing remain available', async ({page}) => {
  const f = await fixture(page);
  await f.start();
  const code = page.getByLabel('کد شش‌رقمی');
  await code.fill('۹۹۹۹۹۹');
  await expect(page.getByRole('alert').filter({hasText:'کد درست نیست.'})).toBeVisible();
  expect(f.attempts).toHaveLength(1);
  await page.getByRole('button', {name:'تأیید و ورود'}).click();
  await expect(page.getByRole('alert').filter({hasText:'کد درست نیست.'})).toBeVisible();
  expect(f.attempts).toHaveLength(2);
  await code.fill('0123456');
  expect(f.attempts).toHaveLength(2);
  await code.fill('012345');
  await expect(page).toHaveURL(/\/provider\/setup\/$/);
  expect(f.attempts).toHaveLength(3);
});

test('WebOTP starts before SMS request and buffers a fast result until the challenge arrives', async ({page}) => {
  const f = await fixture(page,true);
  f.before(async () => {
    expect(await page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.calls)).toBe(1);
    await page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.resolve[0]({code:'012345'}));
    expect(f.attempts).toHaveLength(0);
  });
  await f.start();
  await expect(page).toHaveURL(/\/provider\/setup\/$/);
  expect(f.attempts).toEqual([{challenge_id:'challenge-1',code:'012345'}]);
});

test('resending aborts first reception, and an obsolete listener result cannot submit', async ({page}) => {
  const f = await fixture(page,true);
  await f.start();
  await page.getByRole('button',{name:'ارسال دوبارهٔ کد'}).click();
  await expect.poll(() => page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.calls)).toBe(2);
  expect(await page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.signals[0].aborted)).toBe(true);
  await page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.resolve[0]({code:'012345'}));
  await expect(page.getByLabel('کد شش‌رقمی')).toHaveValue('');
  expect(f.attempts).toHaveLength(0);
  await page.evaluate(() => (window as unknown as OTPWindow).fixtureOTP.resolve[1]({code:'012345'}));
  await expect(page).toHaveURL(/\/provider\/setup\/$/);
  expect(f.attempts).toEqual([{challenge_id:'challenge-2',code:'012345'}]);
});

test('unknown OTP success is recovered through the matching owned session without another POST', async ({page}) => {
  const f = await fixture(page,false,profile.phone);
  await f.start();
  await page.getByLabel('کد شش‌رقمی').fill('012345');
  await expect(page).toHaveURL(/\/provider\/setup\/$/);
  expect(f.attempts).toEqual([{challenge_id:'challenge-1',code:'012345'}]);
});

test('unknown OTP success does not adopt a session for a different phone', async ({page}) => {
  const f = await fixture(page,false,'+989110000000');
  await f.start();
  await page.getByLabel('کد شش‌رقمی').fill('012345');
  await expect(page.getByRole('alert').filter({hasText:'نتیجهٔ درخواست مشخص نیست'})).toBeVisible();
  await expect(page).toHaveURL(/\/login\//);
  expect(f.attempts).toHaveLength(1);
});

for (const [query, expected] of [
  ['ref=PARTNER-ARD&offer=pro-3m-v1&extra=ignore', '/provider/subscription/?offer=pro-3m-v1&ref=partner-ard'],
  ['ref=partner-ard&ref=partner-other&offer=unknown', '/provider/subscription/'],
]) {
  test(`legacy login link resolves only accepted checkout parameters: ${query}`, async ({page}) => {
    const f = await fixture(page);
    const authWrites: string[] = [];
    page.on('request', request => {
      if (request.method()==='POST' && /\/auth\/otp\//.test(request.url())) authWrites.push(request.url());
    });
    await page.goto('/login/?' + query);
    await expect(page).toHaveURL(url => url.pathname + url.search === expected);
    expect(authWrites).toEqual([]);
    expect(f.attempts).toEqual([]);
  });
}
