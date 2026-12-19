import { test, expect, type Page } from '@playwright/test';
const phone=()=>`091${String(Date.now()).slice(-7)}${Math.floor(Math.random()*10)}`;
async function signIn(page:Page,realm:'customer'|'provider',number:string){
 if(realm==='customer'){
  // Customer API isolation remains covered; the public login is provider-only.
  await page.goto('/landing/');
  const requested=await page.request.post('/v1/customer/auth/otp/request',{headers:{Origin:'http://127.0.0.1:18080'},data:{phone:number}});
  expect(requested.status()).toBe(201);
  const challenge=await requested.json();expect(challenge.test_mode).toBe(true);
  const verified=await page.request.post('/v1/customer/auth/otp/verify',{headers:{Origin:'http://127.0.0.1:18080'},data:{challenge_id:challenge.challenge_id,code:'123456'}});expect(verified.status()).toBe(200);
  await page.goto('/account/');
 }else{
  await page.goto('/login/?realm=customer');
  await expect(page.getByRole('radio')).toHaveCount(0);
  await page.getByLabel('شمارهٔ موبایل').fill(number);
  await page.getByRole('button',{name:'دریافت کد ورود'}).click();
  await expect(page.getByText('محیط آزمایشی محلی — پیامک واقعی ارسال نمی‌شود.',{exact:false})).toBeVisible();
  await page.getByLabel('کد شش‌رقمی').fill('۱۲۳۴۵۶');

  await expect(page).toHaveURL('http://127.0.0.1:18080/');
  await expect(page.getByRole('heading',{name:'به دفترت خوش آمدی',exact:true,level:1})).toBeVisible();
 }
 if(realm==='provider')await page.goto('/provider/account/');
 await expect(page.getByLabel('نام و نام خانوادگی')).toBeVisible();
}
for(const realm of ['customer','provider'] as const){
 test(`${realm}: OTP, profile persistence, isolated cookie and logout`,async({page,context},testInfo)=>{
  await page.setViewportSize({width:390,height:844});
  await signIn(page,realm,phone());
  const name=realm==='provider'?'آرایشگر آزمایش':'مشتری آزمایش';
  await page.getByLabel('نام و نام خانوادگی').fill(name);await page.getByLabel('نام و نام خانوادگی').blur();await page.getByRole('button',{name:'ذخیره نام',exact:true}).click();
  await expect(page.getByRole('status')).toContainText('نام ذخیره شد');
  await page.reload();await expect(page.getByLabel('نام و نام خانوادگی')).toHaveValue(name);
  const cookies=await context.cookies();
  for(const kind of ['session','refresh'])expect(cookies.find(c=>c.name===`${realm}_${kind}`)?.httpOnly).toBe(true);
  // A realm-scoped UUID invalidates stale views across tabs. It is not a session credential.
  const key=`vaghty-session-event:${realm}`;
  const storage=await page.evaluate(signalKey=>({
   localKeys:Object.keys(localStorage),
   sessionKeys:Object.keys(sessionStorage),
   validSignal:/^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/.test(localStorage.getItem(signalKey)??''),
   visibleCookieNames:document.cookie.split(';').map(cookie=>cookie.trim().split('=')[0]),
  }),key);
  expect(storage.localKeys).toEqual([key]);
  expect(storage.sessionKeys).toEqual([]);
  expect(storage.validSignal).toBe(true);
  expect(storage.visibleCookieNames).not.toContain(`${realm}_session`);
  expect(storage.visibleCookieNames).not.toContain(`${realm}_refresh`);
  const other=realm==='customer'?'provider':'customer';
  expect((await page.request.get(`/v1/${other}/profile`)).status()).toBe(401);
  await page.screenshot({path:testInfo.outputPath(`${realm}-account.png`),fullPage:true});
  const second=await context.newPage();await second.goto(realm==='provider'?'/provider/account/':'/account/');await expect(second.getByLabel('نام و نام خانوادگی')).toBeVisible();
  await page.getByRole('button',{name:'خروج از حساب'}).click();
  if(realm==='provider'){await expect(page).toHaveURL(/\/login\//);await expect(second).toHaveURL(/\/login\//)}else{await expect(page.getByLabel('شمارهٔ موبایل')).toBeVisible();await expect(second.getByLabel('شمارهٔ موبایل')).toBeVisible()}
  expect((await page.request.get(`/v1/${realm}/profile`)).status()).toBe(401);
 });
}
test('wrong code retains form; OTP cannot be replayed; external next is rejected',async({page})=>{
 await page.goto('/login/?realm=customer&next=https://evil.test');await page.getByLabel('شمارهٔ موبایل').fill(phone());
 const requested=page.waitForResponse(r=>r.url().endsWith('/auth/otp/request'));
 await page.getByRole('button',{name:'دریافت کد ورود'}).click();const challenge=await(await requested).json();
 await page.getByLabel('کد شش‌رقمی').fill('000000');
 await expect(page.getByRole('alert').filter({hasText:'کد نادرست'})).toBeVisible();
 await page.getByLabel('کد شش‌رقمی').fill('123456');await expect(page).toHaveURL('http://127.0.0.1:18080/');
 const replay=await page.request.post('/v1/provider/auth/otp/verify',{headers:{Origin:'http://127.0.0.1:18080'},data:{challenge_id:challenge.challenge_id,code:'123456'}});expect(replay.status()).toBe(400);
});
for(const realm of ['customer','provider'] as const)test(`${realm}: expired access cookie refreshes from HttpOnly refresh; no double login`,async({page,context})=>{
 await signIn(page,realm,phone());const cookies=await context.cookies();
 const access=cookies.find(c=>c.name===`${realm}_session`);expect(access).toBeTruthy();
 await context.clearCookies({name:`${realm}_session`});await page.reload();await expect(page.getByLabel('نام و نام خانوادگی')).toBeVisible();
 const next=(await context.cookies()).find(c=>c.name===`${realm}_session`);expect(next?.value).not.toBe(access?.value);
});
test('320px login is keyboard accessible and has no horizontal overflow',async({page},testInfo)=>{
 await page.setViewportSize({width:320,height:720});await page.goto('/login/');await page.waitForLoadState('networkidle');
 await expect(page.getByRole('heading',{name:'ورود کسب‌وکار به وقتی'})).toBeVisible();await page.getByLabel('شمارهٔ موبایل').focus();await expect(page.getByLabel('شمارهٔ موبایل')).toBeFocused();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
 await page.screenshot({path:testInfo.outputPath('login-320.png'),fullPage:true});
});
