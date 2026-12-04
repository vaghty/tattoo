import {test,expect,type Page} from '@playwright/test';
import {resolve,extname} from 'node:path';
import {readFile} from 'node:fs/promises';
test.beforeEach(async({page})=>{if(process.env.PLAYWRIGHT_EXPORT!=='1')return;await page.route('**/*',async route=>{const path=new URL(route.request().url()).pathname;if(path.startsWith('/v1/'))return route.fallback();const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out','.'+decodeURIComponent(path)+(path.endsWith('/')?'index.html':''));if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out')+'/'))return route.abort();const types:Record<string,string>={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.woff2':'font/woff2','.json':'application/json'};try{await route.fulfill({body:await readFile(file),contentType:types[extname(file)]||'application/octet-stream'})}catch{await route.fulfill({status:404,body:''})}})});
async function fixture(page:Page){
 const calls:{path:string;body:any;key:string|undefined}[]=[];const wallet={sms_enabled:true,spending_rial:'2000000',available_rial:'5000000',held_rial:'200000',transactions:[],payments:[],outgoing:[],kyc:{state:'verified',iban_last4:'1234',error_code:''},payments_enabled:true,refunds_enabled:true,payouts_enabled:true,kyc_enabled:true};let state='ready';let consent=false,needsFresh=false,simulated=false;
 await page.route('**/v1/**',async route=>{const path=new URL(route.request().url()).pathname,method=route.request().method(),body=route.request().postDataJSON();if(method!=='GET')calls.push({path,body,key:route.request().headers()['idempotency-key']});const send=(json:unknown)=>route.fulfill({json});
 if(path.endsWith('/profile'))return send({id:'p1',realm:path.includes('/provider/')?'provider':'customer',name:'آراد',phone:'+989120000000',version:1,csrf_token:'test',memberships:[],test_mode:false});
 if(path.endsWith('/workspace'))return send({id:'s1',username:'arad',version:1,published:true,document:{name:'آرایشگاه آراد',services:[],week:[],exceptions:[]}});
 if(path.endsWith('/wallet'))return send(wallet);
 if(path==='/v1/customer/bookings')return send({items:[]});
 if(path.endsWith('/payments')&&method==='POST')return send({id:'pay_test',state:'created',amount_rial:body.amount_rial,purpose:'topup',booking_id:'',created_at:new Date().toISOString()});
 if(path.endsWith('/payments/pay_test'))return send({id:'pay_test',state,simulated,amount_rial:'1000000',purpose:'topup',booking_id:'',redirect_url:state==='ready'?'https://ipg.vandar.io/v4/token':'',created_at:new Date().toISOString()});
 if(path.endsWith('/withdrawals'))return needsFresh?route.fulfill({status:403,json:{code:'money.fresh_auth_required',message:'کد تازه لازم است.',request_id:'fresh-test'}}):send({id:'out_test',state:'created'});
 if(path.endsWith('/auth/otp/request'))return send({challenge_id:'fresh-challenge',expires_at:new Date(Date.now()+120000).toISOString(),resend_at:new Date(Date.now()+60000).toISOString(),test_mode:true});
 if(path.endsWith('/auth/otp/verify')){needsFresh=false;return send({id:'p1',realm:'provider',name:'آراد',phone:'+989120000000',version:1,csrf_token:'test',memberships:[],test_mode:true})}
 if(path.endsWith('/simulate')){state=body.state==='settled'?'paid':'failed';return send({state:'processing'})}
 if(path.endsWith('/wallet/sms'))return send({id:'sms_test',state:'paid'});
 if(path==='/v1/provider/campaigns'&&method==='GET')return send({available:100,reserved:0,price_rial:'10000',enabled:true,items:[]});
 if(path==='/v1/provider/campaigns/audience')return send({items:[{id:'c1',name:'علی',consent,opted_out:false},{id:'c2',name:'رضا',consent:true,opted_out:true}]});
 if(path.endsWith('/sms-consent')){consent=true;return send({consent:true})}
 if(path==='/v1/provider/campaigns'&&method==='POST')return send({id:'cmp_test',version:1});
 if(path.endsWith('/estimate'))return send({recipients:1,excluded:0,credits:3,token:'proof',preview:'آرایشگاه آراد\nسلام\nلغو: https://example.test/unsubscribe/'});
 if(path.endsWith('/send'))return send({id:'cmp_test',state:'sending'});
 if(path.endsWith('/unsubscribe'))return send({unsubscribed:true});
 return send({items:[]});
 });return{calls,paid:()=>{state='paid'},fresh:()=>{needsFresh=true},simulator:()=>{simulated=true}};
}
test('customer tops up and sees authoritative payment status', async ({page},info) => {
 const fixtureState = await fixture(page);
 const gateway = 'https://ipg.vandar.io/v4/token';
 let visits = 0;
 await page.route(gateway, route => {
   visits++;
   return route.fulfill({ contentType: 'text/html', body: '<title>Simulated gateway</title>' });
 });
 await page.setViewportSize({width:390,height:844});
 await page.goto('/wallet/');
 await expect(page.getByRole('heading',{name:'نوبت‌های من'})).toBeVisible();
 await page.getByRole('button',{name:'ادامه و پرداخت'}).click();
 await expect(page).toHaveURL(gateway);
 const request = fixtureState.calls.find(call => call.path === '/v1/customer/payments');
 expect(request?.body).toEqual({amount_rial:'1000000',quantity:0});
 expect(request?.key).toBeTruthy();
 fixtureState.paid();
 await page.goBack();
 await expect(page).toHaveURL(/payment\/\?realm=customer&id=pay_test$/);
 await expect(page.getByText('پرداخت تأیید شد',{exact:true})).toBeVisible({timeout:10000});
 await expect(page.locator('a[href="'+gateway+'"]')).toHaveCount(0);
 expect(visits).toBe(1);
 await page.screenshot({path:info.outputPath('payment-mobile.png')});
});
test('provider withdraws to verified bank without naming vendor',async({page},info)=>{const f=await fixture(page);await page.setViewportSize({width:390,height:844});await page.goto('/provider/money/');await expect(page.getByText('IR •••• 1234')).toBeVisible();await page.getByRole('button',{name:'درخواست برداشت'}).click();await expect(page.getByRole('status').filter({hasText:'درخواست ثبت شد'})).toBeVisible();expect(f.calls.find(c=>c.path.endsWith('/withdrawals'))?.body).toEqual({amount_rial:'1000000'});await expect(page.locator('body')).not.toContainText(/vandar|وندار/i);expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);await page.screenshot({path:info.outputPath('provider-money-mobile.png')})});
test('campaign records consent, previews segment cost, then sends',async({page},info)=>{const f=await fixture(page);await page.setViewportSize({width:390,height:844});await page.goto('/provider/campaigns/');await expect(page.getByRole('checkbox',{name:'انتخاب رضا'})).toBeDisabled();await page.getByRole('button',{name:'ثبت اجازه',exact:true}).click();await page.getByLabel('اجازه را چگونه دریافت کردی؟').fill('اجازهٔ حضوری امروز');await page.getByRole('button',{name:'ثبت اجازهٔ مشتری'}).click();await page.getByRole('checkbox',{name:'انتخاب علی'}).check();await page.getByLabel('عنوان برای خودت').fill('دعوت دوباره');await page.getByLabel('متن پیام').fill('سلام');await page.getByRole('button',{name:'ذخیره و بررسی هزینه'}).click();await expect(page.getByText(/۳ اعتبار/)).toBeVisible();await page.screenshot({path:info.outputPath('campaign-mobile.png')});await page.getByRole('button',{name:'تأیید و ارسال'}).click();expect(f.calls.some(c=>c.path.endsWith('/send')&&c.body.version===1)).toBe(true);expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)});
test('unsubscribe is explicit and does not run on page load',async({page})=>{const f=await fixture(page);await page.goto('/unsubscribe/?token=un_test');expect(f.calls).toHaveLength(0);await page.getByRole('button',{name:'تأیید لغو دریافت'}).click();await expect(page.getByText('دیگر پیامک تبلیغاتی این آرایشگاه را دریافت نمی‌کنی.')).toBeVisible();expect(f.calls[0].body).toEqual({token:'un_test'})});

test('provider top-up uses purchased funds action without withdrawing income',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/money/');
 await expect(page.getByRole('heading',{name:'اعتبار خریداری‌شده'})).toBeVisible();
 await page.getByRole('button',{name:'افزایش اعتبار',exact:true}).click();
 await page.getByRole('button',{name:'ادامه و پرداخت'}).click();
 await expect(page).toHaveURL(/payment\/\?realm=provider&id=pay_test/);
 expect(f.calls.find(c=>c.path==='/v1/provider/payments')?.body).toEqual({amount_rial:'1000000',quantity:0});
 expect(f.calls.some(c=>c.path.endsWith('/withdrawals'))).toBe(false);
});

test('provider renews OTP inline before retrying withdrawal',async({page})=>{
 const f=await fixture(page);f.fresh();await page.goto('/provider/money/');
 await page.getByLabel('مبلغ برداشت').fill('25000');
 await page.getByRole('button',{name:'درخواست برداشت',exact:true}).click();
 await expect(page.getByRole('heading',{name:'تأیید دوبارهٔ شماره'})).toBeVisible();
 await page.getByRole('button',{name:'دریافت کد تازه'}).click();
 await page.getByLabel('کد تأیید',{exact:true}).fill('123456');
 await page.getByRole('button',{name:'تأیید شماره',exact:true}).click();
 await expect(page.getByRole('heading',{name:'تأیید دوبارهٔ شماره'})).toHaveCount(0);
 await page.getByRole('button',{name:'درخواست برداشت',exact:true}).click();
 await expect(page.getByRole('status').filter({hasText:'درخواست ثبت شد'})).toBeVisible();
 expect(f.calls.filter(c=>c.path.endsWith('/withdrawals'))).toHaveLength(2);
 expect(f.calls.filter(c=>c.path.endsWith('/withdrawals')).map(c=>c.body)).toEqual([{amount_rial:'250000'},{amount_rial:'250000'}]);
 expect(f.calls.some(c=>c.path.endsWith('/logout'))).toBe(false);
});
test('simulator capture stays in app and uses ordinary payment status',async({page})=>{
 const f=await fixture(page);f.simulator();await page.goto('/payment/?realm=customer&id=pay_test');
 await page.getByRole('button',{name:'شبیه‌سازی پرداخت موفق'}).click();
 await expect(page.getByText('پرداخت تأیید شد',{exact:true})).toBeVisible();
 expect(f.calls.find(c=>c.path.endsWith('/simulate'))?.body).toEqual({state:'settled'});
});
test('provider buys SMS credits from purchased balance',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/money/');
 await page.getByRole('button',{name:'خرید پیامک از اعتبار',exact:true}).click();
 await page.getByLabel('تعداد پیامک').fill('10');
 await page.getByRole('button',{name:'خرید اعتبار پیامک',exact:true}).click();
 await expect(page.getByRole('status').filter({hasText:'درخواست ثبت شد'})).toBeVisible();
 expect(f.calls.find(c=>c.path.endsWith('/wallet/sms'))?.body).toEqual({quantity:10});
});
