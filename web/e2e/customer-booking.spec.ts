import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname,resolve } from 'node:path';
test.use({serviceWorkers:'block'});
test.beforeEach(async({page})=>{
 // These businesses are API fixtures, not rows in the real server database.
 await page.route('**/business/@*', async route => route.fulfill({body:await readFile(resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out','business/index.html')),contentType:'text/html'}));
 if(process.env.PLAYWRIGHT_EXPORT!=='1')return;
 await page.route('**/*',async route=>{
  let path=new URL(route.request().url()).pathname;
  if(path.startsWith('/v1/'))return route.fallback();
  if(/^\/business\/@[^/]+\/?$/.test(decodeURIComponent(path)))path='/business/';
  const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out','.'+path+(path.endsWith('/')?'index.html':''));
  if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out')+'/'))return route.abort();
  const types:Record<string,string>={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.woff2':'font/woff2'};
  try{await route.fulfill({body:await readFile(file),contentType:types[extname(file)]||'application/octet-stream'})}catch{await route.fulfill({status:404,body:''})}
 });
});
async function setup(page:Page,{schedule=false,awaiting=false,empty=false,conflict=false,walletMode=false,expiredHold=false,exactDefault=false,activeAccount=false,explicitOverride=''}={}){
 let customer=activeAccount,booking:any=null;const calls:string[]=[];
 const services=[{id:'hair',name:'کوتاهی مو',price_rial:'3000000',duration_minutes:30,deposit_percent:20,archived:false},{id:'beard',name:'اصلاح ریش',price_rial:'1000000',duration_minutes:15,deposit_percent:20,archived:false}];
 if(exactDefault) { services[0]={...services[0],price_rial:'200005',deposit_percent:100}; services.splice(1); }
 const shop={id:'business-test',username:'arad_barber',version:1,published:true,document:{name:'آرایشگاه آراد',owner_name:'آراد رحیمی',bio:'اصلاح دقیق، به سبک خودت.',address:'تهران، خیابان ولیعصر، پلاک ۱۲',neighborhood:'تهران، یوسف‌آباد',services,week:[{day:0,intervals:[{start:'09:00',end:'18:00'}]}],exceptions:[]}};
 const profile={id:'customer-test',realm:'customer',name:'علی رضایی',phone:'+989120000000',version:1,csrf_token:'test',memberships:[],test_mode:true};
 function quote(input:any){const selected=services.filter(s=>input.service_ids.includes(s.id)),duration=selected.reduce((n,s)=>n+s.duration_minutes,0),total=selected.reduce((n,s)=>n+Number(s.price_rial),0),deposit=schedule?0:exactDefault?total:total/5,prepayment=input.prepayment_rial?Number(input.prepayment_rial):deposit;const start=new Date(input.date+'T'+input.start+':00+03:30');return{business_id:shop.id,username:shop.username,business_name:shop.document.name,address:shop.document.address,workspace_version:1,services:selected,date:input.date,start:input.start,starts_at:start.toISOString(),ends_at:new Date(start.getTime()+duration*60000).toISOString(),duration_minutes:duration,total_rial:String(total),deposit_rial:String(deposit),prepayment_rial:String(prepayment),guarantee_rial:"0",due_now_rial:String(prepayment),remaining_rial:String(total-prepayment),policy_version:schedule?'schedule-v1':'free-wallet-v1',expires_at:new Date(Date.now()+600000).toISOString(),token:'signed-fixture',mock_payment:!schedule&&!walletMode}}
 await page.route('**/v1/**',async route=>{
  const url=new URL(route.request().url()),path=url.pathname;calls.push(path);const send=(json:any,status=200)=>route.fulfill({status,json});
  if(path==='/v1/public/businesses/arad_barber')return send(shop);
  if(path==='/v1/public/content')return send({avatar_media_id:'',version:1,items:[]});
  if(path.endsWith('/view'))return route.fulfill({status:204});
  if(path.endsWith('/availability'))return send({date:url.searchParams.get('date'),duration_minutes:45,slots:empty?[]:[{start:'10:00',end:'10:45'},{start:'11:00',end:'11:45'}]});
  if(path.endsWith('/quote')) {
   const input=route.request().postDataJSON();
   if(exactDefault) expect(input).not.toHaveProperty('prepayment_rial');
   if(explicitOverride) expect(input.start).toBe('10:00');
   return send({...quote(input),...(path.startsWith('/v1/customer/')?{customer_binding:'fixture-binding'}:{})});
  }
  if(path==='/v1/provider/profile')return send({...profile,realm:'provider'});
  if(path==='/v1/customer/auth/otp/request')return send({challenge_id:'challenge',test_mode:true,resend_at:new Date(Date.now()+60000).toISOString(),expires_at:new Date(Date.now()+120000).toISOString()});
  if(path==='/v1/customer/auth/otp/verify'){customer=true;return send(profile)}
  if(path==='/v1/customer/profile')return customer?send(profile):send({code:'auth.session_expired',message:'وارد شوید',request_id:'test'},401);
  if(path==='/v1/customer/bookings'){
   if(!customer)return send({code:'auth.session_expired',message:'وارد شوید',request_id:'test'},401);
   if(conflict)return send({code:'shop.schedule_conflict',message:'این ساعت دیگر آزاد نیست.',request_id:'test'},409);
   const input=route.request().postDataJSON().quote;
   if(exactDefault) expect(input).not.toHaveProperty('prepayment_rial');
   if(explicitOverride) expect(input).toMatchObject({prepayment_rial:explicitOverride,start:'10:00'});
   booking={id:'apt_test',status:'held',quote:quote(input),hold_expires_at:new Date(Date.now()+(expiredHold?-1000:300000)).toISOString(),payment_mode:walletMode?'wallet':'mock',payment_status:'pending',created_at:new Date().toISOString()};if(schedule)booking={...booking,status:awaiting?'pending':'confirmed',payment_mode:'none',payment_status:'none',hold_expires_at:null};return send(booking);
  }
  if(path==='/v1/customer/wallet')return send({available_rial:'2000000',held_rial:'0',transactions:[],payments:[],outgoing:[],payments_enabled:true,refunds_enabled:true});
  if(path==='/v1/customer/bookings/apt_test/money')return send({total_rial:booking.quote.total_rial,online_rial:booking.status==='confirmed'?booking.quote.prepayment_rial:'0',offline_rial:'0',settlement_requested:false,available_rial:'2000000',payments_enabled:true,refunds_enabled:true,pending_payment:null});
  if(path==='/v1/customer/bookings/apt_test/fund'){
   expect(route.request().postDataJSON()).toEqual({wallet_rial:'800000',topup_rial:'0',settlement:false});
   booking={...booking,status:'confirmed',payment_status:'paid',hold_expires_at:null};
   return send({booking_id:booking.id,state:'confirmed',payment_id:''});
  }
  if(path==='/v1/customer/bookings/apt_test/confirm'){booking={...booking,status:'confirmed',payment_status:'simulated_succeeded',hold_expires_at:null};return send(booking)}
  if(path==='/v1/customer/bookings/apt_test')return send(booking);
  return send({code:'request.not_found',message:'پیدا نشد',request_id:'test'},404);
 });
 return calls;
}
async function selectAndReview(page:Page){
 await page.goto('/business/@arad_barber');
 await expect(page.getByRole('heading',{name:'آرایشگاه آراد',exact:true})).toBeVisible();
 await expect(page.getByRole('link',{name:/ورود/})).toHaveCount(0);
 await page.getByRole('link',{name:'رزرو نوبت',exact:true}).first().click();
 await expect(page.getByRole('heading',{name:'چه خدماتی می‌خواهی؟'})).toBeVisible();
 await page.getByRole('checkbox').nth(0).check();await page.getByRole('checkbox').nth(1).check();
 await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
 await page.getByRole('button',{name:/10:00/}).click();await page.getByRole('button',{name:'دیدن جزئیات'}).click();
 await expect(page.getByRole('heading',{name:'جزئیات نوبت',exact:true})).toBeVisible();
}
for(const width of [320,390,1280])test(`customer journey late OTP and receipt at ${width}px`,async({page},info)=>{
 await page.setViewportSize({width,height:844});const calls=await setup(page);await selectAndReview(page);
 expect(calls).not.toContain('/v1/customer/profile');expect(calls).not.toContain('/v1/customer/auth/otp/request');
 await page.screenshot({path:info.outputPath(`review-${width}.png`),fullPage:true});
 await verifyCustomer(page);
 await expect(page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'})).toBeVisible();
 await page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'}).click();
 await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toBeVisible();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
 await page.screenshot({path:info.outputPath(`receipt-${width}.png`),fullPage:true});
 await page.reload();await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toBeVisible();
 await expect(page.locator('.booking-success')).toHaveAttribute('data-celebrate','false');
 expect(calls).not.toContain('/v1/provider/auth/otp/request');
});
test('a signed fractional Toman default reaches booking hold without an explicit amount override',async({page})=>{
 const calls=await setup(page,{exactDefault:true});
 await page.goto('/booking/?business=arad_barber&services=hair');
 await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
 await page.getByRole('button',{name:/10:00/}).click();
 await page.getByRole('button',{name:'دیدن جزئیات'}).click();
 const review=page.getByRole('button',{name:'ادامه و تأیید شماره',exact:true});
 await expect(review).toBeEnabled();
 await expect(page.locator('.booking-payment-options')).toHaveCount(0);
 await expect(page.locator('.booking-footer')).toContainText('۲۰٬۰۰۰٫۵ تومان');
 await page.getByRole('button',{name:'بازگشت',exact:true}).click();
 await page.getByRole('button',{name:/11:00/}).click();
 await page.getByRole('button',{name:'دیدن جزئیات'}).click();
 await expect(review).toBeEnabled();
 await verifyCustomer(page);
 // A fixture hold, not a financial result or a confirmed booking.
 await expect(page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'})).toBeVisible();
 expect(calls.filter(path=>path.endsWith('/quote'))).toEqual([
  '/v1/public/businesses/arad_barber/quote',
  '/v1/public/businesses/arad_barber/quote',
  '/v1/customer/businesses/arad_barber/quote',
 ]);
 expect(calls).toContain('/v1/customer/bookings');
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/fund');
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/confirm');
});

test('an authenticated customer can reprice and retain the whole Toman override',async({page,baseURL})=>{
 const calls=await setup(page,{activeAccount:true,explicitOverride:'900010'});
 await page.context().addCookies([{name:'customer_csrf',value:'fixture-csrf',url:baseURL!}]);
 await selectAndReview(page);
 await page.getByText('تغییر مبلغ پیش‌پرداخت (اختیاری)',{exact:true}).click();
 const amount=page.getByLabel(/پیش‌پرداخت دلخواه/), reprice=page.getByRole('button',{name:'به‌روزرسانی مبلغ',exact:true});
 await amount.fill('90001.1');
 await expect(reprice).toBeDisabled();
 await amount.fill('90001');
 await expect(reprice).toBeEnabled();
 await reprice.click();
 const continueButton=page.getByRole('button',{name:'ادامه و تأیید شماره',exact:true});
 await expect(continueButton).toBeEnabled();
 await continueButton.click();
 await page.getByRole('button',{name:'ادامه با این حساب',exact:true}).click();
 await page.getByRole('button',{name:'نگه‌داشتن زمان',exact:true}).click();
 await expect(page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'})).toBeVisible();
 expect(calls.filter(path=>path==='/v1/customer/businesses/arad_barber/quote')).toHaveLength(3);
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/fund');
});

test('no availability offers another day and never asks for login',async({page})=>{
 await setup(page,{empty:true});await page.goto('/booking/?business=arad_barber&services=hair');await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();await expect(page.getByText('برای این روز زمان مناسبی پیدا نشد.')).toBeVisible();await expect(page.getByRole('button',{name:'دیدن روز بعد'})).toBeVisible();await expect(page.getByLabel('شمارهٔ موبایل')).toHaveCount(0);
});

test('legacy wallet hold displays history without funding',async({page})=>{
 const calls=await setup(page,{walletMode:true});await selectAndReview(page);
 await verifyCustomer(page);
 await expect(page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'})).toHaveCount(0);
 await expect(page.getByText('پرداخت آنلاین برای این نوبت فعال نیست.')).toBeVisible();
 await expect(page.getByRole('button',{name:'تأیید پرداخت از کیف پول',exact:true})).toHaveCount(0);
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/fund');
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/confirm');
});

async function verifyCustomer(page:Page){
 await page.getByRole('button',{name:'ادامه و تأیید شماره'}).click();
 await page.getByLabel('شمارهٔ موبایل').fill('09120000000');
 await page.getByRole('button',{name:'دریافت کد تأیید'}).click();
 await page.getByLabel('کد تأیید',{exact:true}).fill('123456');
 await page.getByRole('button',{name:'نگه‌داشتن زمان',exact:true}).click();
}
test('an expired server hold offers a fresh time and cannot submit confirmation',async({page})=>{
 const calls=await setup(page,{expiredHold:true});await selectAndReview(page);await verifyCustomer(page);
 await expect(page.locator('.booking-hold')).toContainText('مهلت نگه‌داشتن این زمان تمام شد.');
 await expect(page.getByRole('link',{name:'انتخاب زمان تازه'})).toBeVisible();
 await expect(page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'})).toHaveCount(0);
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/confirm');
});
test('a booking collision preserves chosen services and offers recovery without a receipt',async({page})=>{
 const calls=await setup(page,{conflict:true});await selectAndReview(page);await verifyCustomer(page);
 await expect(page.locator('.request-state[role=alert]')).toContainText('این ساعت دیگر آزاد نیست.');
 await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toHaveCount(0);
 await page.locator('.booking-recovery').getByRole('button',{name:'بررسی دوباره'}).click();
 await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟'})).toBeVisible();
 await page.getByRole('button',{name:'بازگشت',exact:true}).click();
 await expect(page.getByRole('checkbox').nth(0)).toBeChecked();await expect(page.getByRole('checkbox').nth(1)).toBeChecked();
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/confirm');
});
test('a rapid double tap submits one confirmation and exposes an honest pending state',async({page})=>{
 const calls=await setup(page);await selectAndReview(page);await verifyCustomer(page);
 let release!:()=>void,confirmations=0;const gate=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/customer/bookings/apt_test/confirm',async route=>{confirmations++;await gate;await route.fallback()});
 try{
  await page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'}).dblclick();
  await expect(page.locator('.client-book')).toBeDisabled();
  await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toHaveCount(0);
  expect(confirmations).toBe(1);
 }finally{release()}
 await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toBeVisible();
 expect(calls.filter(path=>path==='/v1/customer/bookings/apt_test/confirm')).toHaveLength(1);
});

test('wallet hold expiry explains recovery and disables new funding',async({page},info)=>{
 await page.setViewportSize({width:390,height:844});
 const calls=await setup(page,{walletMode:true,expiredHold:true});await selectAndReview(page);await verifyCustomer(page);
 await expect(page.locator('.booking-hold')).toContainText('مهلت نگه‌داشتن این زمان تمام شد.');
 await expect(page.getByRole('link',{name:'انتخاب زمان تازه',exact:true})).toBeVisible();
 await expect(page.getByRole('button',{name:'بررسی وضعیت نوبت',exact:true})).toBeVisible();
 await expect(page.getByRole('button',{name:'تأیید پرداخت از کیف پول',exact:true})).toHaveCount(0);
 expect(calls).not.toContain('/v1/customer/bookings/apt_test/fund');
 await page.screenshot({path:info.outputPath('wallet-expired-hold-recovery-390.png'),fullPage:true});
});

test('browser Back and Forward follow checkout stages without losing the selected services',async({page})=>{
 await setup(page);await selectAndReview(page);
 await page.goBack();await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟',exact:true})).toBeVisible();
 await expect(page.locator('.booking-footer strong').first()).toHaveText('10:00');
 await page.goBack();await expect(page.getByRole('heading',{name:'چه خدماتی می‌خواهی؟',exact:true})).toBeVisible();
 await expect(page.getByRole('checkbox').nth(0)).toBeChecked();await expect(page.getByRole('checkbox').nth(1)).toBeChecked();
 await page.goForward();await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟',exact:true})).toBeVisible();
 await page.goForward();await expect(page.getByRole('heading',{name:'جزئیات نوبت',exact:true})).toBeVisible();
});

test('a small phone recovers a dropped availability read without reloading services', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await page.addInitScript(() => {
    for (const [object, property] of [
      [AbortSignal, 'any'], [AbortSignal, 'timeout'], [AbortSignal.prototype, 'throwIfAborted'],
      [window, 'structuredClone'], [Crypto.prototype, 'randomUUID'],
    ] as const) Object.defineProperty(object, property, { configurable: true, value: undefined });
    sessionStorage.setItem('booking-draft-v1:business-test', '{"ids":null}');
  });
  const calls = await setup(page);
  await page.route('**/availability?*', route => route.abort('connectionreset'), { times: 1 });
  await page.goto('/booking/?business=arad_barber');
  await page.getByRole('checkbox').first().check();
  await page.getByRole('button', { name: 'انتخاب زمان', exact: true }).click();
  await expect(page.locator('.booking-recovery')).toBeVisible();
  await page.locator('.booking-recovery button').click();
  await page.getByRole('button', { name: /10:00/ }).click();
  await page.getByRole('button', { name: 'دیدن جزئیات' }).click();
  await verifyCustomer(page);
  await page.getByRole('button', { name: 'پرداخت آزمایشی و ثبت نوبت' }).click();
  await expect(page.getByRole('heading', { name: 'نوبتت ثبت شد' })).toBeVisible();
  expect(calls.filter(path => path === '/v1/public/businesses/arad_barber')).toHaveLength(1);
  expect(calls.filter(path => path === '/v1/customer/bookings')).toHaveLength(1);
});

for (const [width,scheme] of [[320,'dark'],[768,'light']] as const) {
 test(`one-click first-slot review and no booking or payment after OTP at ${width}px`,async({page})=>{
  await page.setViewportSize({width,height:820});
  await page.emulateMedia({colorScheme:scheme,reducedMotion:'reduce'});
  const calls=await setup(page);
  await page.goto('/booking/?business=arad_barber&services=hair');
  await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
  await expect(page.getByRole('button',{name:'مرور اولین ساعت'})).toBeEnabled();
  await expect(page.locator('.booking-footer strong')).toHaveText('10:00');
  await page.getByRole('button',{name:'مرور اولین ساعت'}).click();
  await expect(page.getByRole('heading',{name:'جزئیات نوبت',exact:true})).toBeFocused();
  await expect(page.getByText('تغییر مبلغ پیش‌پرداخت (اختیاری)')).toBeVisible();
  expect(calls).not.toContain('/v1/customer/profile');
  await page.getByRole('button',{name:'ادامه و تأیید شماره'}).click();
  await page.getByLabel('شمارهٔ موبایل').fill('09120000000');
  await page.getByRole('button',{name:'دریافت کد تأیید'}).click();
  await page.getByLabel('کد تأیید',{exact:true}).fill('۱۲۳۴۵۶');
  await expect(page.getByRole('heading',{name:'زمان را نگه دار',exact:true})).toBeFocused();
  await expect(page.getByText('این زمان تا تأیید نهایی رزرو نمی‌شود')).toBeVisible();
  expect(calls.filter(path=>path.includes('/auth/otp/verify'))).toHaveLength(1);
  expect(calls).not.toContain('/v1/customer/bookings');
  expect(calls.some(path=>path.endsWith('/fund')||path.endsWith('/confirm'))).toBe(false);
  await expect(page.locator('.booking-ready')).toContainText('10:00');
  expect(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth+1)).toBe(true);
  await page.getByRole('button',{name:'نگه‌داشتن زمان',exact:true}).click();
  await expect(page.locator('.booking-hold')).toBeVisible();
  expect(calls.filter(path=>path==='/v1/customer/bookings')).toHaveLength(1);
  expect(calls.some(path=>path.endsWith('/fund')||path.endsWith('/confirm'))).toBe(false);
 });
}

test('unavailable business offers discovery without requesting OTP or slots',async({page})=>{
 const calls=await setup(page);
 await page.goto('/booking/?business=closed_example');
 await expect(page.getByText('رزرو آنلاین این صفحه در دسترس نیست.')).toBeVisible();
 await expect(page.getByRole('link',{name:'جست‌وجوی کسب‌وکارها'})).toHaveAttribute('href','/discover/');
 await expect(page.getByLabel('شمارهٔ موبایل')).toHaveCount(0);
 expect(calls.some(path=>path.endsWith('/availability')||path.includes('/auth/otp/'))).toBe(false);
});

test('changing dates never exposes a slow previous-day slot as the first available',async({page})=>{
 await setup(page);
 let release!:()=>void;
 const wait=new Promise<void>(resolve=>{release=resolve});
 let requests=0;
 await page.route('**/availability?*',async(route)=>{
  const first=++requests===1;
  if(first)await wait;
  await route.fulfill({json:{slots:[first?{start:'10:00',end:'10:30'}:{start:'12:00',end:'12:30'}]}}).catch(e=>{if(!first)throw e});
 });
 try{
  await page.goto('/booking/?business=arad_barber&services=hair');
  await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
  await expect.poll(()=>requests).toBe(1);
  await page.getByRole('button',{name:'هفتهٔ بعد'}).click();
  await expect(page.locator('.booking-footer strong')).toHaveText('12:00');
  release();
  await expect(page.getByRole('button',{name:/10:00/})).toHaveCount(0);
  await page.getByRole('button',{name:'مرور اولین ساعت'}).click();
  await expect(page.locator('.booking-details')).toContainText('12:00');
 }finally{release()}
});

test('mobile can go back while availability is stalled and refresh the same day on return', async ({page}) => {
  await page.setViewportSize({width:320,height:640});
  const calls = await setup(page);
  const writes: string[] = [];
  page.on('request', request => {
    const path = new URL(request.url()).pathname;
    if(path.startsWith('/v1/') && request.method() !== 'GET' && request.method() !== 'HEAD') writes.push(path);
  });
  const dates: string[] = [];
  let release!: () => void, finish!: () => void;
  const gate = new Promise<void>(resolve => { release = resolve; });
  const firstHandled = new Promise<void>(resolve => { finish = resolve; });
  await page.route('**/availability?*', async route => {
    dates.push(new URL(route.request().url()).searchParams.get('date') ?? '');
    const first = dates.length === 1;
    if (first) await gate;
    try {
      await route.fulfill({json:{slots:[first?{start:'10:00',end:'10:30'}:{start:'12:00',end:'12:30'}]}});
    } catch (error) {
      // The first browser request is intentionally cancelled by leaving the step.
      if (!first) throw error;
    } finally { if (first) finish(); }
  });

  try {
    await page.goto('/booking/?business=arad_barber&services=hair');
    const chooseTime = page.getByRole('button',{name:'انتخاب زمان',exact:true});
    await chooseTime.click();
    await expect.poll(() => dates.length).toBe(1);
    await expect(page.getByText('در حال بررسی زمان‌های آزاد…')).toBeVisible();
    await expect(page.getByRole('button',{name:/مرور اولین ساعت|دیدن جزئیات/})).toBeDisabled();

    const back = page.getByRole('button',{name:'بازگشت',exact:true});
    await expect(back).toBeEnabled({timeout:3000});
    await back.click();
    await expect(page.getByRole('heading',{name:'چه خدماتی می‌خواهی؟',exact:true})).toBeVisible();
    await expect(page.getByRole('checkbox').first()).toBeChecked();
    expect(dates).toHaveLength(1);

    await chooseTime.click();
    await expect(page.getByRole('button',{name:/12:00/})).toBeVisible();
    release();
    await firstHandled;
    await expect(page.getByRole('button',{name:/10:00/})).toHaveCount(0);
    expect(dates).toEqual([dates[0], dates[0]]);
    expect(calls.filter(path => path === '/v1/public/businesses/arad_barber')).toHaveLength(1);
    expect(writes).toEqual([]);
  } finally { release(); }
});

test('mobile review heading and browser history commit together after the quote', async ({page}) => {
 await page.setViewportSize({width:320,height:640});
 const calls=await setup(page);
 let release!: () => void;
 let didRequestQuote=false;
 const gate=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/public/businesses/*/quote', async route=>{
  didRequestQuote=true;
  await gate;
  await route.fallback();
 });
 await page.addInitScript(() => {
  const committed: (number|null)[]=[];
  (window as Window & { bookingReviewMarkers?: (number|null)[] }).bookingReviewMarkers=committed;
  let previous: string|undefined|null;
  new MutationObserver(()=>{
   const title=document.getElementById('booking-title')?.textContent;
   if(title==='جزئیات نوبت'&&previous!==title) committed.push(history.state?.vaghtyBookingStep?.step??null);
   previous=title;
  }).observe(document,{subtree:true,childList:true,characterData:true});
 });
 try {
  await page.goto('/booking/?business=arad_barber&services=hair');
  await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
  await page.getByRole('button',{name:'مرور اولین ساعت'}).click();
  await expect.poll(()=>didRequestQuote).toBe(true);
  await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟',exact:true})).toBeVisible();
  release();
  await expect(page.getByRole('heading',{name:'جزئیات نوبت',exact:true})).toBeVisible();
  expect(await page.evaluate(()=>(window as Window & {bookingReviewMarkers?: (number|null)[]}).bookingReviewMarkers)).toEqual([2]);
  await page.goBack();
  await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟',exact:true})).toBeVisible();
  await expect(page.locator('.booking-footer strong')).toHaveText('10:00');
  expect(calls.filter(path=>path.endsWith('/quote'))).toHaveLength(1);
  expect(calls.some(path=>path.startsWith('/v1/customer/'))).toBe(false);
 } finally {release()}
});

test('schedule-v1 confirms directly without finance',async({page,baseURL})=>{
 await page.setViewportSize({width:360,height:800});
 const calls=await setup(page,{activeAccount:true,schedule:true});
 await page.context().addCookies([{name:'customer_csrf',value:'fixture-csrf',url:baseURL!}]);
 await selectAndReview(page);
 await expect(page.getByText(/بیعانه|پرداخت/)).toHaveCount(0);
 await page.getByRole('button',{name:'ادامه و تأیید شماره'}).click();
 await page.getByRole('button',{name:'ادامه با این حساب'}).click();
 await page.getByRole('button',{name:'تأیید نهایی نوبت'}).click();
 await expect(page.getByRole('heading',{name:'نوبتت ثبت شد'})).toBeVisible();
 await expect(page.getByText('شمارهٔ پیگیری',{exact:true})).toBeVisible();
 await expect(page.getByText(/بیعانه|پرداخت/)).toHaveCount(0);
 await page.screenshot({path:process.env.BOOKED_SCREENSHOT??'test-results/Booked.png',fullPage:true});
 expect(calls.filter(p=>/\/(money|payments|fund|wallet|confirm)$/.test(p))).toEqual([]);
});

test('pending schedule receipt stays read-only and never enters financial confirmation',async({page,baseURL})=>{
 const calls=await setup(page,{activeAccount:true,schedule:true,awaiting:true});
 await page.context().addCookies([{name:'customer_csrf',value:'fixture-csrf',url:baseURL!}]);
 await selectAndReview(page);
 await page.getByRole('button',{name:'ادامه و تأیید شماره'}).click();
 await page.getByRole('button',{name:'ادامه با این حساب'}).click();
 await page.getByRole('button',{name:'تأیید نهایی نوبت'}).click();
 await expect(page.getByText('این نوبت هنوز تأیید نشده است.')).toBeVisible();
 await expect(page.getByText('نوبتت ثبت شد')).toHaveCount(0);
 await expect(page.getByText(/بیعانه|پرداخت|انتخاب زمان تازه/)).toHaveCount(0);
 await page.getByRole('button',{name:'به‌روزرسانی وضعیت'}).click();
 await expect.poll(()=>calls.filter(p=>p.endsWith('/bookings/apt_test')).length).toBeGreaterThan(0);
 expect(calls.filter(p=>/\/(money|payments|fund|wallet|confirm)$/.test(p))).toEqual([]);
 expect(calls.filter(p=>p.endsWith('/customer/bookings'))).toHaveLength(1);
});

test('invalid hold receipt and throttled retry preserve the signed original command', async ({page}) => {
 await setup(page);
 const attempts: {key:string, body:string|null}[]=[];
 await page.route('**/v1/customer/bookings', async route=>{
  const req=route.request();
  attempts.push({key:req.headers()['idempotency-key'],body:req.postData()});
  if(attempts.length===1)return route.fulfill({json:{id:'apt_wrong',status:'confirmed',quote:{business_id:'different'}}});
  if(attempts.length===2)return route.fulfill({status:429,json:{code:'rate.limited'}});
  return route.fallback();
 });
 await selectAndReview(page);
 await verifyCustomer(page);
 const retry=page.locator('.booking-recovery button');
 await expect(page.getByRole('button',{name:'نگه‌داشتن زمان'})).toBeDisabled();
 await expect(page).not.toHaveURL(/apt_wrong/);
 const profile=page.waitForResponse('**/v1/customer/profile');
 await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'customer'}})));
 await profile;
 await expect(retry).toBeEnabled();
 await expect(page.getByRole('button',{name:'نگه‌داشتن زمان'})).toBeDisabled();
 expect(attempts).toHaveLength(1);
 await retry.click();
 await expect(page.getByText(/نتیجهٔ درخواست قبلی/)).toBeVisible();
 await expect(page.getByRole('button',{name:'بازگشت',exact:true})).toBeDisabled();
 await retry.click();
 await expect(page).toHaveURL(/id=apt_test/);
 expect(attempts[0].key).toBeTruthy();
 expect(attempts).toEqual(Array(3).fill(attempts[0]));
});

test('private receipt with a different id is rejected before rendering',async({page})=>{
 await setup(page);
 await page.route('**/v1/customer/bookings/apt_expected',route=>route.fulfill({json:{
  id:'apt_other',status:'confirmed',quote:{business_id:'biz',business_name:'PRIVATE_WRONG_RECEIPT',services:[]}
 }}));
 await page.goto('/booking/?id=apt_expected');
 await expect(page.getByText(/اطلاعات نوبت با درخواست هم‌خوانی ندارد/)).toBeVisible();
 await expect(page.locator('body')).not.toContainText('PRIVATE_WRONG_RECEIPT');
});

for (const change of ['day','services'] as const) {
  test('Forward cannot revive review after changing '+change, async ({page}) => {
    await setup(page);
    await selectAndReview(page);
    await page.goBack();
    await expect(page.locator('.booking-days')).toBeVisible();
    if (change === 'day') {
      await page.locator('.booking-days [aria-pressed=false]').first().click();
    } else {
      await page.goBack();
      for (const box of await page.getByRole('checkbox').all()) await box.uncheck();
      await page.goForward();
    }
    await page.goForward();
    const expected = change === 'day' ? 'چه زمانی برایت مناسب است؟' : 'چه خدماتی می‌خواهی؟';
    await expect(page.locator('#booking-title')).toHaveText(expected,{timeout:3000});
    await expect(page.locator('.booking-slots [aria-pressed=true]')).toHaveCount(0);
  });
}
