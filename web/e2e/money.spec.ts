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
 if(path.endsWith('/estimate'))return send({recipients:1,excluded:0,credits:3,token:'proof',preview:'آرایشگاه آراد\nسلام\nلغو: https://example.test/unsubscribe/?token=un_00000000000000000000000002'});
 if(path.endsWith('/send'))return send({id:'cmp_test',state:'sending'});
 if(path.endsWith('/unsubscribe'))return send({unsubscribed:true});
 return send({items:[]});
 });return{calls,paid:()=>{state='paid'},fresh:()=>{needsFresh=true},simulator:()=>{simulated=true}};
}
test('campaign records consent, previews segment cost, then sends',async({page},info)=>{const f=await fixture(page);await page.setViewportSize({width:390,height:844});await page.goto('/provider/campaigns/');await expect(page.getByRole('checkbox',{name:'انتخاب رضا'})).toBeDisabled();await page.getByRole('button',{name:'ثبت اجازه',exact:true}).click();await page.getByLabel('اجازه را چگونه دریافت کردی؟').fill('اجازهٔ حضوری امروز');await page.getByRole('button',{name:'ثبت اجازهٔ مشتری'}).click();await page.getByRole('checkbox',{name:'انتخاب علی'}).check();await page.getByLabel('عنوان برای خودت').fill('دعوت دوباره');await page.getByLabel('متن پیام').fill('سلام');await page.getByRole('button',{name:'ذخیره و بررسی هزینه'}).click();await expect(page.getByText(/۳ اعتبار/)).toBeVisible();await expect(page.locator('.campaign-preview')).not.toContainText('un_000');await page.screenshot({path:info.outputPath('campaign-mobile.png')});await page.getByRole('button',{name:'تأیید و ارسال'}).click();expect(f.calls.some(c=>c.path.endsWith('/send')&&c.body.version===1)).toBe(true);expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true)});
test('unsubscribe is explicit and does not run on page load',async({page})=>{const f=await fixture(page);await page.goto('/unsubscribe/?token=un_00000000000000000000000001');expect(f.calls).toHaveLength(0);await page.getByRole('button',{name:'تأیید لغو دریافت'}).click();await expect(page.getByText('دیگر پیامک تبلیغاتی این کسب‌وکار را دریافت نمی‌کنی.')).toBeVisible();expect(f.calls[0].body).toEqual({token:'un_00000000000000000000000001'})});

for (const simulated of [false,true]) {
 test('customer bookmarks cannot launch gateway or simulator, simulated='+simulated,async({page})=>{
  const f=await fixture(page);
  if(simulated) f.simulator();
  const redirects:string[]=[];
  await page.route('https://ipg.vandar.io/**',route=>{redirects.push(route.request().url());return route.abort()});
  await page.clock.install();
  await page.goto('/payment/?realm=customer&id=pay_test&start=1');
  await expect(page.getByText('این صفحه فقط برای پیگیری پرداخت قبلی است.')).toBeVisible();
  await page.clock.runFor(1000);
  await expect(page.locator('.money-payment a[href^="https://ipg.vandar.io"]')).toHaveCount(0);
  await expect(page.getByRole('button',{name:/شبیه‌سازی/})).toHaveCount(0);
  expect(redirects).toEqual([]);
  expect(f.calls.filter(c=>c.path.endsWith('/simulate'))).toEqual([]);
 });
}

test('invalid or repeated unsubscribe parameters are removed without sending',async({page})=>{
 const f=await fixture(page);
 const token='un_'+'1'.repeat(26);
 for(const query of ['token=un_bad','token='+token+'&token='+token,'token='+token+'%0a']){
  await page.goto('/unsubscribe/?'+query);
  await expect(page.getByRole('main').getByRole('alert')).toContainText('لینک معتبر نیست');
  await expect(page).toHaveURL(/\/unsubscribe\/$/);
  await expect(page.getByRole('button',{name:'تأیید لغو دریافت'})).toBeDisabled();
 }
 expect(f.calls).toEqual([]);
});

test('unsubscribe needs positive acknowledgement and never echoes a rejected token',async({page})=>{
 await fixture(page);
 const token='un_'+'2'.repeat(26);
 let attempts=0;
 await page.route('**/v1/public/sms/unsubscribe',route=>{
  expect(route.request().headers().referer).toBeUndefined();
  expect(route.request().postDataJSON()).toEqual({token});
  if(!attempts++)return route.fulfill({status:204});
  return route.fulfill({status:404,json:{message:'شناسهٔ نامعتبر '+token}});
 });
 await page.goto('/unsubscribe/?token='+token);
 await expect(page).toHaveURL(/\/unsubscribe\/$/);
 const button=page.getByRole('button',{name:'تأیید لغو دریافت'});
 await button.evaluate(node=>{(node as HTMLButtonElement).click();(node as HTMLButtonElement).click()});
 await expect(page.getByRole('main').getByRole('alert')).toContainText('هنوز تأیید نشده');
 expect(attempts).toBe(1);
 await button.click();
 await expect(page.getByRole('main').getByRole('alert')).toContainText('لینک معتبر نیست');
 await expect(page.locator('body')).not.toContainText(token);
 expect(await page.evaluate(()=>JSON.stringify([history.state,localStorage,sessionStorage]))).not.toContain(token);
 await expect(button).toBeDisabled();
});
