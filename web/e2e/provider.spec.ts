import { test, expect, type Page } from '@playwright/test';
import { randomUUID } from 'node:crypto';
import { execFileSync } from 'node:child_process';
const phone=()=>`091${String(Date.now()).slice(-7)}${Math.floor(Math.random()*10)}`;
const origin='http://127.0.0.1:18080';
async function login(page:Page){await page.goto('/login/');await expect(page.getByRole('radio')).toHaveCount(0);await page.getByLabel('شمارهٔ موبایل').fill(phone());await page.getByRole('button',{name:'دریافت کد ورود'}).click();await page.getByLabel('کد شش‌رقمی').fill('123456');await page.getByRole('button',{name:'تأیید و ورود'}).click();await expect(page).toHaveURL(origin+'/');await expect(page.getByRole('heading',{name:'خانهٔ من'})).toBeVisible()}
async function setTime(page:Page,label:string,hour:string,minute:string){await page.getByRole('button',{name:label,exact:true}).click();await page.getByRole('radio',{name:'ساعت '+hour,exact:true}).click();await page.getByRole('radio',{name:'دقیقه '+minute,exact:true}).click()}
async function profile(page:Page){return (await page.request.get('/v1/provider/profile')).json()}
async function headers(page:Page,version?:number){const p=await profile(page);return {Origin:origin,'X-CSRF-Token':p.csrf_token,'Idempotency-Key':randomUUID(),...(version?{'If-Match':`"${version}"`}:{})}}
function tomorrow(){const d=new Date();d.setUTCDate(d.getUTCDate()+1);return new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Tehran',year:'numeric',month:'2-digit',day:'2-digit'}).format(d)}
async function fixture(page:Page){await login(page);const r=await page.request.post('/v1/provider/workspace',{headers:await headers(page,1),data:{published:true,document:{name:'آرایشگاه آزمون',owner_name:'آراد آزمون',address:'خیابان آزمون، پلاک ۱۲',neighborhood:'تهران، محله آزمون',services:[{id:'',name:'کوتاهی مو',price_rial:'3000000',duration_minutes:30,deposit_percent:0,archived:false}],week:Array.from({length:7},(_,day)=>({day,intervals:[{start:'00:00',end:'23:59'}]})),exceptions:[]}}});expect(r.status()).toBe(200);return r.json()}

test('provider journey: saved setup, public profile, client, appointment, move, cancellation and mobile UI',async({page,context},info)=>{
 test.setTimeout(90000);await page.setViewportSize({width:390,height:844});await login(page);await page.getByRole('link',{name:'تکمیل دفتر'}).click();
 await page.getByLabel('نام و نام خانوادگی آرایشگر').fill('آراد رحیمی');await page.getByLabel('نام آرایشگاه (ضروری)',{exact:true}).fill('آرایشگاه آراد');await page.getByLabel('شهر و محله').fill('تهران، یوسف‌آباد');await page.getByLabel('آدرس دقیق').fill('خیابان اصلی، پلاک ۱۲');
 // Hiding the tab must not discard a draft.
 await page.evaluate(()=>{Object.defineProperty(document,'hidden',{configurable:true,value:true});document.dispatchEvent(new Event('visibilitychange'))});await page.evaluate(()=>{Object.defineProperty(document,'hidden',{configurable:true,value:false});document.dispatchEvent(new Event('visibilitychange'))});await expect(page.getByLabel('نام آرایشگاه (ضروری)',{exact:true})).toHaveValue('آرایشگاه آراد');
 await page.getByRole('button',{name:'ذخیره و ادامه'}).click();await page.getByRole('button',{name:'افزودن خدمت',exact:true}).click();await page.getByLabel('نام خدمت ضروری',{exact:true}).fill('کوتاهی مو');await page.getByLabel('قیمت (ریال)').fill('3000000');await page.getByRole('button',{name:'۳۰ دقیقه',exact:true}).click();await page.getByRole('button',{name:/افزودن به خدمات|ثبت تغییرات خدمت/}).click();await page.getByRole('button',{name:'ذخیره و ادامه'}).click();
 for(const day of ['شنبه','یکشنبه','دوشنبه','سه‌شنبه','چهارشنبه','پنجشنبه','جمعه'])await page.getByRole('switch',{name:'روز کاری '+day,exact:true}).check();
 await page.evaluate(()=>scrollTo(0,0));await page.screenshot({path:info.outputPath('hours-390.png')});await page.getByRole('button',{name:'ذخیره و ادامه'}).click();await page.getByRole('button',{name:'ذخیره و ادامه'}).click();await page.getByRole('button',{name:'انتشار صفحهٔ آرایشگاه',exact:true}).click();await expect(page.getByRole('status').filter({hasText:'منتشر است'})).toBeVisible();
 const w=await(await page.request.get('/v1/provider/workspace')).json();const publicPage=await context.newPage();await publicPage.goto(`/business/?id=${w.id}`);await expect(publicPage.getByRole('heading',{name:'آرایشگاه آراد'})).toBeVisible();await publicPage.getByRole('button',{name:'خدمات',exact:true}).click();await expect(publicPage.getByRole('heading',{name:'کوتاهی مو'})).toBeVisible();await publicPage.close();
 await page.goto('/');await page.locator('.profile-trigger').click();await expect(page.getByRole('navigation',{name:'حساب کاربری'})).toBeVisible();await page.getByRole('navigation',{name:'حساب کاربری'}).getByRole('link',{name:'مشتری‌ها',exact:true}).click();
 await page.getByRole('button',{name:'افزودن مشتری'}).click();await page.getByLabel('نام مشتری',{exact:true}).fill('مشتری وفادار');await page.getByLabel('شمارهٔ مشتری').fill('09123456789');await page.getByRole('button',{name:'ذخیرهٔ مشتری'}).click();await expect(page.getByRole('heading',{name:'مشتری وفادار'})).toBeVisible();
 await page.goto('/provider/calendar/?date='+tomorrow());await expect(page.locator('.schedule-span.free')).toHaveCount(1);await page.getByRole('button',{name:'نوبت دستی',exact:true}).click();await page.getByRole('combobox',{name:'مشتری',exact:true}).selectOption({label:'مشتری وفادار — +989123456789'});await setTime(page,'ساعت شروع','10','00');await page.getByRole('button',{name:'ثبت نوبت',exact:true}).click();await expect(page.locator('.schedule-appointment')).toHaveCount(1);await expect(page.locator('.schedule-span.free')).toHaveCount(2);
 await page.locator('.schedule-appointment').click();await page.getByRole('button',{name:'جابجایی',exact:true}).click();await setTime(page,'ساعت شروع','11','00');await page.getByRole('button',{name:'ذخیرهٔ زمان تازه'}).click();await expect(page.locator('.schedule-appointment')).toHaveAttribute('aria-label',/11:00/);
 await page.evaluate(()=>scrollTo(0,0));await page.screenshot({path:info.outputPath('calendar-390.png')});await page.locator('.schedule-appointment').click();await page.getByRole('button',{name:'لغو نوبت',exact:true}).click();await page.getByRole('button',{name:'تأیید لغو نوبت'}).click();await expect(page.locator('.schedule-appointment')).toHaveCount(0);await expect(page.locator('.schedule-span.free')).toHaveCount(1);
 await page.setViewportSize({width:320,height:760});for(const route of ['/provider/','/provider/services/','/provider/hours/','/provider/profile/']){await page.goto(route);await page.waitForLoadState('networkidle');expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth),route).toBe(false)}
});

test('media CRUD, avatar, public privacy, image validation and statistics',async({page,browser},info)=>{
 test.setTimeout(90000);await page.setViewportSize({width:390,height:844});const w=await fixture(page);await page.goto('/provider/profile/');await page.getByRole('button',{name:'پست تازه',exact:true}).click();
 const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jRZkAAAAASUVORK5CYII=','base64');
 // Generate a valid photographic-size PNG locally in the browser, never fetch remote content.
 const data=await page.evaluate(()=>{const c=document.createElement('canvas');c.width=500;c.height=500;const ctx=c.getContext('2d')!;ctx.fillStyle='#e7ded9';ctx.fillRect(0,0,500,500);ctx.fillStyle='#ca2a02';ctx.fillRect(80,100,340,300);return c.toDataURL('image/png').split(',')[1]});const image=Buffer.from(data,'base64');void png;
 await page.getByLabel('انتخاب عکس').setInputFiles({name:'portfolio.png',mimeType:'image/png',buffer:image});await page.getByRole('textbox',{name:'توضیح',exact:true}).fill('کوتاهی کلاسیک');await page.getByRole('button',{name:'ذخیره',exact:true}).click();await expect(page.getByRole('button',{name:'ویرایش پست کوتاهی کلاسیک'})).toBeVisible();
 await page.getByRole('button',{name:'تغییر عکس پروفایل'}).click();await page.getByLabel('انتخاب عکس').setInputFiles({name:'avatar.png',mimeType:'image/png',buffer:image});await page.getByRole('button',{name:'ذخیره',exact:true}).click();await expect(page.locator('.social-avatar img')).toBeVisible();
 await page.getByRole('button',{name:'استوری تازه',exact:true}).click();await page.getByLabel('انتخاب عکس').setInputFiles({name:'story.png',mimeType:'image/png',buffer:image});await page.getByRole('textbox',{name:'توضیح',exact:true}).fill('امروز در آرایشگاه');await page.getByRole('button',{name:'ذخیره',exact:true}).click();await page.getByRole('button',{name:'استوری‌ها',exact:true}).click();await expect(page.getByRole('button',{name:'ویرایش استوری امروز در آرایشگاه'})).toBeVisible();
 const publicContext=await browser.newContext();const publicPage=await publicContext.newPage();await publicPage.goto(origin+`/business/?id=${w.id}`);await expect(publicPage.getByRole('button',{name:'امروز در آرایشگاه'})).toBeVisible();await publicPage.reload();await expect(publicPage.getByRole('button',{name:'کوتاهی کلاسیک',exact:true})).toBeVisible();await publicContext.close();
 await page.getByRole('button',{name:'پست‌ها',exact:true}).click();await page.getByRole('button',{name:'ویرایش پست کوتاهی کلاسیک'}).click();await page.getByRole('textbox',{name:'توضیح',exact:true}).fill('کوتاهی کلاسیک تازه');await page.getByRole('button',{name:'ذخیره',exact:true}).click();await expect(page.getByRole('button',{name:'ویرایش پست کوتاهی کلاسیک تازه'})).toBeVisible();
 await page.evaluate(()=>scrollTo(0,0));await page.screenshot({path:info.outputPath('profile-390.png')});await page.getByRole('button',{name:'ویرایش پست کوتاهی کلاسیک تازه'}).click();await page.getByRole('button',{name:'حذف',exact:true}).click();await page.getByRole('button',{name:'تأیید حذف محتوا'}).click();await expect(page.locator('.portfolio-item')).toHaveCount(0);
 const contact=await page.request.post('/v1/provider/clients',{headers:await headers(page),data:{id:'',name:'مشتری امروز',phone:'09123456789',version:1,archived:false}});expect(contact.status()).toBe(200);const client=await contact.json();
 const booked=await page.request.post('/v1/provider/appointments',{headers:await headers(page),data:{client_id:client.id,service_id:w.document.services[0].id,date:tomorrow(),start:'10:00'}});expect(booked.status()).toBe(200);const appointment=await booked.json();expect(appointment.id).toMatch(/^apt_[0-9A-Z]{26}$/);
 // Set only this fixture appointment to today's morning; never access deployment DB.
 execFileSync('docker',['compose','-f','../compose.test.yaml','exec','-T','postgres','psql','-U','barbers_test','-d','barbers_test','-v','ON_ERROR_STOP=1','-c',`UPDATE appointments SET starts_at=((clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date+time '09:00') AT TIME ZONE 'Asia/Tehran', ends_at=((clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date+time '09:30') AT TIME ZONE 'Asia/Tehran' WHERE id='${appointment.id}'`],{timeout:30000,stdio:'pipe'});
 await page.goto('/');await page.getByRole('link',{name:'مشاهده و شروع خدمت'}).click();await page.getByRole('button',{name:'شروع خدمت',exact:true}).click();await page.getByRole('button',{name:'تأیید و ذخیره',exact:true}).click();await page.locator('.schedule-appointment').click();await page.getByRole('button',{name:'پایان خدمت',exact:true}).click();await page.getByLabel('مبلغ دریافت‌شده (ریال)').fill('2900000');await page.getByRole('button',{name:'تأیید و ذخیره',exact:true}).click();await page.goto('/');await expect(page.locator('.dh-money-value')).toHaveText('۲۹۰٬۰۰۰');await page.getByRole('button',{name:'همهٔ نوبت‌ها'}).click();await expect(page.locator('.dh-status-completed')).toBeVisible();await page.evaluate(()=>scrollTo(0,0));await page.screenshot({path:info.outputPath('dashboard-390.png')});
});

test('ambiguous booking response keeps its key across tab hide; no duplicate write',async({page})=>{
 test.setTimeout(60000);const w=await fixture(page);const c=await page.request.post('/v1/provider/clients',{headers:await headers(page),data:{id:'',name:'مشتری بازیابی',phone:'09123456789',version:1,archived:false}});expect(c.status()).toBe(200);
 await page.goto('/provider/calendar/?date='+tomorrow());await page.getByRole('button',{name:'نوبت دستی',exact:true}).click();await page.getByRole('combobox',{name:'مشتری',exact:true}).selectOption({label:'مشتری بازیابی — +989123456789'});await setTime(page,'ساعت شروع','10','00');
 const keys:string[]=[];let first=true;await page.route('**/v1/provider/appointments',async route=>{keys.push(route.request().headers()['idempotency-key']);if(first){first=false;const response=await route.fetch();expect(response.status()).toBe(200);await page.evaluate(()=>{Object.defineProperty(document,'hidden',{configurable:true,value:true});document.dispatchEvent(new Event('visibilitychange'))});await route.abort('failed');await page.evaluate(()=>{Object.defineProperty(document,'hidden',{configurable:true,value:false});document.dispatchEvent(new Event('visibilitychange'))})}else await route.continue()});
 await page.getByRole('button',{name:'ثبت نوبت',exact:true}).click();await expect(page.getByRole('button',{name:'بررسی نتیجهٔ همان درخواست'})).toBeVisible();await page.getByRole('button',{name:'بررسی نتیجهٔ همان درخواست'}).click();await expect(page.locator('.schedule-appointment')).toHaveCount(1);expect(keys).toHaveLength(2);expect(keys[0]).toBe(keys[1]);
 const cal=await(await page.request.get('/v1/provider/calendar?date='+tomorrow())).json();expect(cal.appointments).toHaveLength(1);expect(cal.appointments[0].service_id).toBe(w.document.services[0].id);
});

test('dirty setup warns before leaving; dashboard clears old statistics on reload failure',async({page})=>{
 test.setTimeout(90000);await fixture(page);await page.goto('/provider/services/');await page.getByRole('button',{name:'ویرایش کوتاهی مو'}).click();await page.getByLabel('نام خدمت ضروری',{exact:true}).fill('پیش‌نویس نگه‌داشته');await page.getByRole('button',{name:/افزودن به خدمات|ثبت تغییرات خدمت/}).click();
 let warned=false;page.once('dialog',async dialog=>{warned=true;await dialog.dismiss()});await page.getByRole('navigation',{name:'مدیریت آرایشگاه'}).getByRole('link',{name:'تقویم',exact:true}).click();expect(warned).toBe(true);await expect(page).toHaveURL(/\/provider\/services\//);await expect(page.getByRole('heading',{name:'پیش‌نویس نگه‌داشته'})).toBeVisible();
 page.once('dialog',dialog=>dialog.accept());await page.getByRole('navigation',{name:'مدیریت آرایشگاه'}).getByRole('link',{name:'خانه',exact:true}).click();await expect(page.locator('.dh-money')).toBeVisible();
 await page.route('**/v1/provider/home?*',route=>route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({code:'test.unavailable',message:'آمار موقتاً در دسترس نیست.',request_id:'test'})}));await page.reload();await expect(page.getByRole('alert').filter({hasText:'آمار موقتاً'})).toBeVisible();await expect(page.locator('.dh-money')).toHaveCount(0);
});

test('client CRUD: edit, archive, restore, Persian search and unsaved changes at 320px', async ({ page }) => {
 await page.setViewportSize({width:320,height:760});
 await fixture(page);
 await page.goto('/provider/clients/');
 await page.getByRole('button',{name:'افزودن مشتری'}).click();
 await page.getByLabel('نام مشتری',{exact:true}).fill('مشتری نگه‌داری');
 await page.getByLabel('شمارهٔ مشتری').fill('09123456789');
 page.once('dialog', dialog => dialog.dismiss());
 await page.getByRole('dialog').getByRole('button',{name:'بستن',exact:true}).click();
 await expect(page.getByLabel('نام مشتری',{exact:true})).toHaveValue('مشتری نگه‌داری');
 await page.getByRole('button',{name:'ذخیرهٔ مشتری',exact:true}).click();
 await expect(page.getByRole('heading',{name:'مشتری نگه‌داری'})).toBeVisible();
 await page.getByRole('button',{name:'ویرایش مشتری نگه‌داری',exact:true}).click();
 await page.getByLabel('نام مشتری',{exact:true}).fill('مشتری تازه‌شده');
 await page.getByRole('button',{name:'ذخیرهٔ مشتری',exact:true}).click();
 await expect(page.getByRole('heading',{name:'مشتری تازه‌شده'})).toBeVisible();
 await page.getByRole('searchbox').fill('۹۱۲۳۴۵');
 await expect(page.locator('.client-list article')).toHaveCount(1);
 await page.getByRole('button',{name:'ویرایش مشتری تازه‌شده',exact:true}).click();
 await page.getByRole('button',{name:'بایگانی مشتری',exact:true}).click();
 await page.getByRole('button',{name:'تأیید بایگانی مشتری',exact:true}).click();
 await expect(page.locator('.client-list article')).toHaveCount(0);
 await page.getByLabel('نمایش بایگانی').check();
 await expect(page.locator('.client-list article')).toHaveCount(1);
 await page.getByRole('button',{name:'ویرایش مشتری تازه‌شده',exact:true}).click();
 await page.getByLabel('بازگرداندن از بایگانی').check();
 await page.getByRole('button',{name:'ذخیرهٔ مشتری',exact:true}).click();
 await page.getByLabel('نمایش بایگانی').uncheck();
 await expect(page.locator('.client-list article')).toHaveCount(1);
 await page.reload();
 await expect(page.getByRole('heading',{name:'مشتری تازه‌شده'})).toBeVisible();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
});
