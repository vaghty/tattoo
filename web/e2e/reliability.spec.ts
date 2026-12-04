import { test, expect, type Page } from '@playwright/test';
test.use({serviceWorkers:'block'});
async function fixture(page:Page) {
 let calendarReads=0;
 await page.route('**/v1/**',route=>{
  const url=new URL(route.request().url()),path=url.pathname;
  if(path.endsWith('/profile'))return route.fulfill({json:{id:'p1',realm:'provider',name:'آراد',phone:'+989120000000',memberships:[],version:1}});
  if(path.endsWith('/workspace'))return route.fulfill({json:{id:'w1',version:1,published:false,document:{name:'آرایشگاه',services:[],week:[],exceptions:[]}}});
  if(path.endsWith('/calendar/range')){calendarReads++;return route.fulfill({json:{days:[{date:url.searchParams.get('from'),spans:[{start:'00:00',end:'24:00',state:'closed'}],appointments:[]}]}})}
  if(path.endsWith('/notifications/stream'))return route.abort();
  return route.fulfill({json:{items:[],next_cursor:''}});
 });
 return {reads:()=>calendarReads};
}
test('loading is accessible, reduced-motion aware and never loads a canvas engine',async({page})=>{
 await page.emulateMedia({reducedMotion:'reduce'});
 await page.setViewportSize({width:320,height:760});
 let release!:()=>void;const wait=new Promise<void>(r=>{release=r});
 await page.route('**/v1/**',async route=>{await wait;await route.fulfill({status:401,json:{code:'auth.session_expired',message:'وارد شوید'}})});
 await page.goto('/login/');
 await expect(page.locator('.session-loading [role=status]')).toBeVisible();
 await expect(page.locator('.session-loading canvas')).toHaveCount(0);
 expect(await page.locator('.session-loading > img').evaluate(el=>getComputedStyle(el).animationName)).toBe('none');
 expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
 release();await expect(page.getByRole('button',{name:'دریافت کد ورود',exact:true})).toBeVisible();
});
test('offline state is visible and reconnect restores the screen', async ({page,context}) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await fixture(page);
  await page.goto('/provider/clients/');
  const addClient = page.getByRole('button', { name: 'افزودن مشتری' });
  const preview = page.getByTestId('offline-read-panel');
  await expect(addClient).toBeVisible();

  // Loopback can remain reachable when Chromium's external network is offline.
  await page.route('**/logo.svg', route => route.abort('internetdisconnected'));
  await context.setOffline(true);
  await page.evaluate(() => window.dispatchEvent(new Event('offline')));
  await expect(page.locator('.connection-banner')).toContainText('ارتباط با وقتی برقرار نشد');
  await expect(preview).toContainText('اطلاعات آفلاین قابل نمایش نیست');
  await expect(addClient).toBeHidden();

  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/v1/provider/profile', async route => { await pending; await route.fallback(); });
  const rechecking = page.waitForRequest(req => new URL(req.url()).pathname === '/v1/provider/profile');
  await page.unroute('**/logo.svg');
  await context.setOffline(false);
  await page.evaluate(() => window.dispatchEvent(new Event('online')));
  try {
    await rechecking;
    await expect(page.locator('.connection-banner')).toHaveCount(0);
    // Do not reopen private controls just because the OS signalled connectivity.
    await expect(addClient).toBeHidden();
  } finally { release(); }

  await expect(preview).toHaveCount(0);
  await expect(addClient).toBeVisible();
});
test('calendar reacts to the actual worker event and polls when realtime is unavailable',async({page})=>{
 await page.clock.install();const f=await fixture(page);await page.goto('/provider/calendar/');
 await expect(page.locator('.schedule-scroll')).toBeVisible();
 const before=f.reads();
 await page.evaluate(()=>navigator.serviceWorker.dispatchEvent(new MessageEvent('message',{data:{type:'barbers-notification'}})));
 await expect.poll(f.reads).toBeGreaterThan(before);
 const after=f.reads();await page.clock.fastForward(31000);
 await expect.poll(f.reads).toBeGreaterThan(after);
});
test('client read failure has recovery and does not pretend the list is empty',async({page})=>{
 await fixture(page);
 await page.route('**/v1/provider/clients?*',route=>route.fulfill({status:503,json:{code:'test.unavailable',message:'فهرست در دسترس نیست',request_id:'req_test'}}));
 await page.goto('/provider/clients/');
 await expect(page.locator('.request-state[role=alert]')).toContainText('فهرست در دسترس نیست');
 await expect(page.locator('.empty-workspace')).toHaveCount(0);
 await page.unroute('**/v1/provider/clients?*');await page.getByRole('button',{name:'تلاش دوباره',exact:true}).click();
 await expect(page.getByRole('heading',{name:'مشتری فعالی در فهرست نیست'})).toBeVisible();
});

test('workspace settings opens on the first click and closes with Escape',async({page})=>{
 await fixture(page);await page.goto('/provider/clients/');
 const trigger=page.locator('button[aria-label="تنظیمات و مدیریت"]');await trigger.click();
 const settings=page.getByRole('dialog',{name:'تنظیمات و مدیریت'});
 await expect(settings.getByRole('navigation',{name:'حساب و صفحه'})).toBeVisible();
 await expect(trigger).toHaveAttribute('aria-expanded','true');
 await page.keyboard.press('Escape');await expect(trigger).toBeFocused();
 await expect(settings).toHaveCount(0);
});

test('a reachable site works when the phone reports offline', async ({page}) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'onLine', { value: false, configurable: true }));
  await fixture(page);
  const proof = page.waitForResponse(r => r.url().endsWith('/logo.svg') && r.request().method() === 'HEAD');
  await page.goto('/provider/clients/');
  expect((await proof).ok()).toBe(true);
  await expect(page.locator('.connection-banner')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'افزودن مشتری' })).toBeVisible();
});

test('startup recovery works when the app scripts fail to arrive', async ({page}) => {
  await page.clock.install();
  await page.route('**/_next/static/chunks/**/*.js', route => route.abort());
  await page.goto('/landing/');
  await expect(page.locator('.hero h1')).toBeVisible();
  await page.clock.fastForward(13000);
  const retry = page.locator('#startup-recovery a');
  await expect(retry).toBeVisible();
  await page.unroute('**/_next/static/chunks/**/*.js');
  await Promise.all([page.waitForNavigation(), retry.click()]);
  await expect(page.locator('#startup-recovery')).toHaveCount(0);
});
