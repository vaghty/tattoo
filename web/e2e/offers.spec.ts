import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname,resolve } from 'node:path';
import type { Offer, OfferCard, OfferDefinition, OfferTemplate, OfferCustomerArea, BookingQuote } from '../lib/api/contract';

const services=[{id:'hair',name:'کوتاهی مو',price_rial:'3000000',duration_minutes:30,deposit_percent:20,archived:false},{id:'beard',name:'اصلاح ریش',price_rial:'1000000',duration_minutes:15,deposit_percent:20,archived:false}];
const client={id:'cli_00000000000000000000000001',name:'سارا آزمون',phone:'+989121234567',archived:false,version:1};
const workspace={id:'biz-offers',username:'offers_fixture',version:1,published:true,document:{name:'آرایشگاه رها',owner_name:'رها',bio:'برای یک رسیدگی تازه',address:'تهران، خیابان آزمون',neighborhood:'تهران',services,week:[{day:0,intervals:[{start:'09:00',end:'18:00'}]}],exceptions:[]}};
const performance={views:0,assignments:0,reservations:0,bookings:0,completed:0,cancelled:0,new_customers:0,reactivated:0,discount_rial:'0',gross_rial:'0',net_rial:'0'};
function definition(personal=false):OfferDefinition{return {name:personal?'تخفیف اختصاصی':'اولین نوبت با تخفیف',description:'برای وقت بعدی تو',message:'یک هدیه برای تو',category:personal?'personal':'acquisition',template_id:personal?'personal':'first_visit',status:'draft',discount:{type:'percentage',value:personal?'30':'50',cap_rial:'0',minimum_rial:'0'},service_ids:personal?['beard']:['hair'],excluded_service_ids:[],employee_ids:[],audience:personal?'assigned':'everyone',segment_ids:[],rules:personal?[]:[{type:'FIRST_COMPLETED_VISIT'}],any_of:[],schedule:{starts_at:null,expires_at:null,appointment_from:null,appointment_until:null,weekdays:[],hours:[],relative_days:0,timezone:'Asia/Tehran'},per_customer_limit:1,usage_period:'lifetime',global_limit:0,budget_rial:'0',manual_selection:false,priority:0,stacking:'single',cancellation_policy:'restore',reward:{kind:'none',count:0,amount_rial:'0',valid_days:30,repeat:false},visibility:{public:!personal,profile:true,badge:!personal,featured:!personal,services:true,booking:true,customer:true,badge_text:personal?'':'۵۰٪ تخفیف اولین نوبت',style:'gift'},notify:personal}}
function card(personal=false,expiry:string|null=null):OfferCard{const d=definition(personal);return {id:personal?'off-personal':'off-first',business_id:workspace.id,username:workspace.username,business_name:workspace.document.name,name:d.name,description:d.description,message:d.message,discount:d.discount,service_ids:d.service_ids,excluded_service_ids:[],expires_at:expiry,conditions:personal?['فقط برای خود شما']:['ویژهٔ اولین مراجعه به این مجموعه'],visibility:d.visibility,private:personal,status:'available',remaining:null,progress:0,target:0,...(personal?{service_prices:[{service_id:'beard',original_rial:'1000000',discount_rial:'300000',final_rial:'700000'}]}:{})}}
const profile=(realm:string)=>({id:realm+'-offers-fixture',realm,name:realm==='provider'?'رها':'سارا',phone:client.phone,version:1,csrf_token:'csrf',memberships:[],test_mode:true});
async function fixture(page:Page,{unknown=false,publicExpiry=null as string|null,personal=false,customer=false}={}){
 if(process.env.PLAYWRIGHT_EXPORT==='1')await page.route('**/*',async route=>{let path=decodeURIComponent(new URL(route.request().url()).pathname);if(path.startsWith('/v1/'))return route.fallback();if(path.startsWith('/business/@'))path='/business/';const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out','.'+path+(path.endsWith('/')?'index.html':''));if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out')+'/'))return route.abort();const types:Record<string,string>={'.html':'text/html','.txt':'text/plain','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.woff2':'font/woff2'};try{await route.fulfill({body:await readFile(file),contentType:types[extname(file)]??'application/octet-stream'})}catch{await route.fulfill({status:404,body:''})}});
 if(customer)await page.context().addCookies([{name:'customer_csrf',value:'csrf',domain:'127.0.0.1',path:'/'}]);
 const templates:OfferTemplate[]=[false,true].map(p=>({id:p?'personal':'first_visit',icon:'gift',title:definition(p).name,description:'یک پیشنهاد ساده برای مشتری',enabled:true,needs_dates:false,definition:definition(p)}));
 const writes:{key:string;body:any}[]=[],items:Offer[]=[];let booking:any=null;
 const area:OfferCustomerArea={items:personal?[card(true)]:[],history:[],notifications:[],preferences:{birthday:'',notifications:false,measurements:false},next_cursor:''};
 function quote(body:any):BookingQuote{const selected=services.filter(s=>body.service_ids.includes(s.id)),date=body.date,start=body.start,at=new Date(date+'T'+start+':00+03:30'),gross=selected.reduce((n,s)=>n+Number(s.price_rial),0),saving=selected.some(s=>s.id==='hair')?1500000:0,total=gross-saving,deposit=total/5;const d=definition();d.status='active';return {business_id:workspace.id,username:workspace.username,business_name:workspace.document.name,address:workspace.document.address,workspace_version:1,services:selected,date,start,starts_at:at.toISOString(),ends_at:new Date(+at+selected.reduce((n,s)=>n+s.duration_minutes,0)*60000).toISOString(),duration_minutes:selected.reduce((n,s)=>n+s.duration_minutes,0),original_rial:String(gross),discount_rial:String(saving),total_rial:String(total),deposit_rial:String(deposit),prepayment_rial:String(deposit),guarantee_rial:'0',due_now_rial:String(deposit),remaining_rial:String(total-deposit),policy_version:'free-wallet-v1',expires_at:new Date(Date.now()+600000).toISOString(),token:'signed-offers-fixture',mock_payment:true,customer_binding:'own-customer',...(saving?{applied_offer:{offer_id:'off-first',version:1,definition:d,discount_rial:String(saving),lines:[]}}:{}),eligible_offers:saving?[{id:'off-first',name:d.name,discount_rial:String(saving)}]:[],price_lines:selected.map(s=>({service_id:s.id,original_rial:s.price_rial,discount_rial:s.id==='hair'?'1500000':'0',final_rial:s.id==='hair'?'1500000':s.price_rial}))}}
 await page.route('**/v1/**',async route=>{const r=route.request(),url=new URL(r.url()),path=url.pathname,method=r.method();const send=(json:any,status=200)=>route.fulfill({json,status});
  if(path.endsWith('/notifications/stream'))return route.abort();
  if(path==='/v1/provider/profile')return send(profile('provider'));
  if(path==='/v1/customer/profile')return customer?send(profile('customer')):send({code:'auth.session_expired',message:'ورود لازم است',request_id:'test'},401);
  if(path.endsWith('/workspace')||path==='/v1/public/businesses/offers_fixture')return send(workspace);
  if(path==='/v1/public/content')return send({items:[],version:1,avatar_media_id:''});
  if(path.endsWith('/offers/templates'))return send(templates);
  if(path==='/v1/provider/offer-segments')return send([]);
  if(path==='/v1/provider/offer-audience')return send({items:[{id:client.id,name:client.name,completed:2,active_offers:0}],next_cursor:'',total:1});
  if(path==='/v1/provider/offers'&&method==='GET')return send({items,next_cursor:''});
  if(path==='/v1/provider/offers'&&method==='POST'){writes.push({key:r.headers()['idempotency-key'],body:r.postDataJSON()});const o:Offer={id:'off-created',business_id:workspace.id,version:1,definition:r.postDataJSON().definition,effective_status:'active',created_at:new Date().toISOString(),updated_at:new Date().toISOString(),performance:{...performance,assignments:r.postDataJSON().client_ids.length}};if(!items.length)items.push(o);if(unknown&&writes.length===1)return route.abort('failed');return send(o)}
  if(path==='/v1/provider/clients')return send({items:[client],next_cursor:''});
  if(path==='/v1/provider/clients/'+client.id)return send({client,profile:{email:'',alternate_phone:'',company:'',address:'',birthday:'',description:''},private_note:'',note_version:1,activity:[],activity_truncated:false,created_at:null,updated_at:null,last_visit:null,next_visit:null,completed_appointments:2,recorded_receipts_rial:'6000000'});
  if(path==='/v1/provider/clients/'+client.id+'/appointments')return send({items:[],next_cursor:''});
  if(path==='/v1/provider/clients/'+client.id+'/offers')return send({...area,items:items.length?[card(true)]:[]});
  if(path==='/v1/public/businesses/offers_fixture/offers')return send({items:[card(false,publicExpiry)],next_cursor:''});
  if(path==='/v1/customer/offers')return send(area);
  if(path.endsWith('/availability'))return send({date:url.searchParams.get('date'),slots:[{start:'10:00',end:'10:45'}],duration_minutes:45});
  if(path.endsWith('/quote'))return send(quote(r.postDataJSON()));
  if(path==='/v1/customer/bookings'&&method==='POST'){booking={id:'apt-offers',status:'held',quote:quote(r.postDataJSON().quote),hold_expires_at:new Date(Date.now()+300000).toISOString(),payment_mode:'mock',payment_status:'pending',created_at:new Date().toISOString()};return send(booking)}
  if(path==='/v1/customer/bookings/apt-offers/confirm'){booking={...booking,status:'confirmed',hold_expires_at:null,payment_status:'simulated_succeeded'};return send(booking)}
  if(path==='/v1/customer/bookings/apt-offers')return send(booking);
  if(path.endsWith('/view'))return send({recorded:true});
  return send({items:[],unread_count:0,next_cursor:''});
 });return {writes,area,items};
}

test('provider publishes a configurable first-visit offer and retries exact unknown command',async({page},info)=>{
 await page.setViewportSize({width:390,height:844});const f=await fixture(page,{unknown:true});await page.goto('/provider/offers/');await page.getByRole('button',{name:'ساخت پیشنهاد جدید'}).click();await page.getByRole('button',{name:/اولین نوبت با تخفیف/}).click();let dialog=page.getByRole('dialog');await dialog.getByLabel('درصد تخفیف',{exact:true}).fill('50');for(let i=0;i<4;i++)await dialog.getByRole('button',{name:'ادامه',exact:true}).click();await expect(dialog.getByLabel('پیش‌نمایش پیشنهاد')).toBeVisible();await dialog.getByRole('button',{name:'انتشار پیشنهاد'}).click();await expect(dialog.getByRole('button',{name:'بررسی همان درخواست ذخیره'})).toBeVisible();await dialog.getByRole('button',{name:'بررسی همان درخواست ذخیره'}).click();await expect(page.getByText('پیشنهاد ذخیره شد.',{exact:true})).toBeVisible();expect(f.writes).toHaveLength(2);expect(f.writes[0]).toEqual(f.writes[1]);expect(f.writes[1].body.definition.discount.value).toBe('50');expect(f.writes[1].body.definition.rules).toEqual([{type:'FIRST_COMPLETED_VISIT'}]);expect(f.writes[1].body.definition.status).toBe('active');expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBeTruthy();await page.screenshot({path:info.outputPath('offers-management-390.png'),fullPage:true});
});
test('CRM quick action creates a private30percent offer in the customer file',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/clients/');await page.getByRole('button',{name:'پرونده '+client.name}).click();await page.getByRole('button',{name:'ارسال پیشنهاد ویژه'}).click();const quick=page.getByRole('dialog').last();await quick.getByLabel('درصد تخفیف',{exact:true}).fill('30');await quick.getByRole('button',{name:'ثبت پیشنهاد اختصاصی'}).click();await expect.poll(()=>f.writes.length).toBe(1);expect(f.writes[0].body.client_ids).toEqual([client.id]);expect(f.writes[0].body.definition.visibility.public).toBe(false);expect(f.writes[0].body.definition.discount.value).toBe('30');expect(Date.parse(f.writes[0].body.definition.schedule.expires_at)).toBeGreaterThan(Date.now());await expect(page.getByText(/تخفیف اختصاصی · ۳۰٪/)).toBeVisible();
});
test('profile badge opens conditions and disappears at expiry without reloading',async({page})=>{
 await page.clock.install({time:new Date('2026-10-21T12:00:00Z')});await fixture(page,{publicExpiry:'2026-10-21T12:00:04Z'});await page.goto('/business/@offers_fixture');const badge=page.getByRole('button',{name:'۵۰٪ تخفیف اولین نوبت',exact:true});await expect(badge).toBeVisible();await badge.click();await expect(page.getByRole('dialog').getByText('ویژهٔ اولین مراجعه به این مجموعه')).toBeVisible();await expect(page.getByRole('dialog').getByRole('link',{name:'رزرو با تخفیف'})).toHaveAttribute('href',/offer=off-first/);await page.clock.fastForward(5000);await expect(badge).toHaveCount(0);await expect(page.getByRole('dialog')).toHaveCount(0);
});
test('personal service pricing and MyOffers stay Persian and fit320pixels',async({page},info)=>{
 await page.setViewportSize({width:320,height:800});const f=await fixture(page,{personal:true,customer:true});await page.goto('/business/@offers_fixture');await page.getByRole('tab',{name:'خدمات',exact:true}).click();const service=page.getByRole('article').filter({has:page.getByRole('heading',{name:'اصلاح ریش',exact:true})});await expect(service.locator('strong')).toContainText('۷۰٬۰۰۰ تومان');await expect(service.locator('del')).toHaveText('۱۰۰٬۰۰۰ تومان');await expect(service).toContainText('پیشنهاد ویژه برای شما');await page.goto('/offers/');await expect(page.getByRole('heading',{name:'پیشنهادهای من',exact:true,level:1})).toBeVisible();await expect(page.getByText('۳۰٪ تخفیف',{exact:true})).toBeVisible();expect(await page.evaluate(()=>document.documentElement.dir)).toBe('rtl');expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBeTruthy();await page.screenshot({path:info.outputPath('my-offers-320.png'),fullPage:true});const storage=await page.evaluate(()=>JSON.stringify({...localStorage,...sessionStorage}));expect(storage).not.toContain(client.name);expect(storage).not.toContain('off-personal');expect(f.area.items).toHaveLength(1);
});
test('multi-service checkout shows eligible line saving and immutable discounted receipt',async({page},info)=>{
 await page.setViewportSize({width:390,height:844});await fixture(page,{customer:true});await page.goto('/booking/?business=offers_fixture&services=hair,beard');await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();await page.getByRole('button',{name:/10:00/}).click();await page.getByRole('button',{name:'دیدن جزئیات'}).click();await expect(page.getByText('تخفیف اعمال شد',{exact:true})).toBeVisible();await expect(page.locator('.booking-details').getByText('۲۵۰٬۰۰۰ تومان',{exact:true})).toBeVisible();await page.getByRole('button',{name:'ادامه و تأیید شماره'}).click();await page.getByRole('button',{name:'ادامه با این حساب'}).click();await page.getByRole('button',{name:'نگه‌داشتن زمان',exact:true}).click();await page.getByRole('button',{name:'پرداخت آزمایشی و ثبت نوبت'}).click();await expect(page.getByRole('heading',{name:'نوبتت ثبت شد',exact:true})).toBeVisible();await expect(page.locator('.booking-details').getByText('اولین نوبت با تخفیف',{exact:true})).toBeVisible();expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBeTruthy();await page.screenshot({path:info.outputPath('offer-receipt-390.png'),fullPage:true});await page.reload();await expect(page.getByText('تخفیف اعمال شد',{exact:true})).toBeVisible();
});
test('customer session invalidation clears a personalized review before checkout',async({page})=>{
 await fixture(page,{customer:true});await page.goto('/booking/?business=offers_fixture&services=hair,beard');await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();await page.getByRole('button',{name:/10:00/}).click();await page.getByRole('button',{name:'دیدن جزئیات'}).click();await expect(page.getByText('تخفیف اعمال شد',{exact:true})).toBeVisible();await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'customer'}})));await expect(page.getByRole('heading',{name:'چه زمانی برایت مناسب است؟',exact:true})).toBeVisible();await expect(page.getByText('تخفیف اعمال شد',{exact:true})).toHaveCount(0);
});

test('segment changes require a new audience review before explicit publication',async({page})=>{
 await page.setViewportSize({width:390,height:844});
 const f=await fixture(page);
 let version=1;
 await page.route('**/v1/provider/offer-segments',route=>route.fulfill({json:[
  {id:'seg',name:'مشتریان ویژه',count:version,version,client_ids:[]}
 ]}));
 await page.goto('/provider/offers/');
 await page.getByRole('button',{name:'ساخت پیشنهاد جدید'}).click();
 await page.getByRole('button',{name:/اولین نوبت با تخفیف/}).click();
 const dialog=page.getByRole('dialog');
 const next=dialog.getByRole('button',{name:'ادامه',exact:true});
 await next.click();
 await dialog.getByLabel('این پیشنهاد برای چه کسانی است؟').selectOption('segment');
 const group=dialog.getByRole('checkbox',{name:/مشتریان ویژه/});
 const publish=dialog.getByRole('button',{name:'انتشار پیشنهاد'});
 for(const count of ['۱','۲']){
  await group.check();
  for(let i=0;i<3;i++)await next.click();
  const preview=dialog.getByLabel('پیش‌نمایش پیشنهاد');
  await expect(preview).toContainText('مشتریان ویژه · '+count+' مشتری');
  await expect(preview).toContainText('شروع به وقت تهران · هنگام انتشار');
  await expect(preview).toContainText('پایان به وقت تهران · بدون تاریخ پایان ثابت');
  await dialog.locator('form').evaluate((node:HTMLFormElement)=>node.requestSubmit());
  expect(f.writes).toHaveLength(0);
  version=2;
  await publish.click();
  if(count==='۱'){
   await expect(dialog.getByText(/گروه مشتریان تغییر کرده/)).toBeVisible();
   await expect(group).not.toBeChecked();
   expect(f.writes).toHaveLength(0);
  }
 }
 await expect(page.getByText('پیشنهاد ذخیره شد.',{exact:true})).toBeVisible();
 expect(f.writes).toHaveLength(1);
 expect(f.writes[0].body.definition.segment_ids).toEqual(['seg']);
});

test('changing audience filters clears old results and a repeated cursor never selects a partial audience',async({page})=>{
 const f=await fixture(page);
 await page.route('**/v1/provider/offer-audience?*',route=>{
  const q=new URL(route.request().url()).searchParams.get('q');
  return route.fulfill({json:{items:[{id:q||'first',name:q||'مخاطب قدیمی',completed:1,active_offers:0}],next_cursor:'again',total:2}});
 });
 await page.goto('/provider/offers/');
 await page.getByRole('button',{name:'ساخت پیشنهاد جدید'}).click();
 await page.getByRole('button',{name:/اولین نوبت با تخفیف/}).click();
 const dialog=page.getByRole('dialog');
 await dialog.getByRole('button',{name:'ادامه',exact:true}).click();
 await dialog.getByLabel('این پیشنهاد برای چه کسانی است؟').selectOption('assigned');
 await expect(dialog.getByRole('checkbox',{name:/مخاطب قدیمی/})).toBeVisible();
 await dialog.getByLabel('نام یا شمارهٔ کامل مشتری').fill('جستجوی تازه');
 await expect(dialog.getByRole('checkbox',{name:/مخاطب قدیمی/})).toHaveCount(0);
 await expect(dialog.getByRole('checkbox',{name:/جستجوی تازه/})).toBeVisible();
 await dialog.getByRole('button',{name:'انتخاب همهٔ نتایج فیلتر'}).click();
 await expect(dialog.getByText('فهرست مخاطبان کامل دریافت نشد.')).toBeVisible();
 await expect(dialog.getByText(/۰ انتخاب‌شده/)).toBeVisible();
 expect(f.writes).toEqual([]);
});

async function openAudience(page:Page,kind:'assigned'|'segment'){
 await page.goto('/provider/offers/');
 await page.getByRole('button',{name:'ساخت پیشنهاد جدید'}).click();
 await page.getByRole('button',{name:/اولین نوبت با تخفیف/}).click();
 const dialog=page.getByRole('dialog');
 const next=dialog.getByRole('button',{name:'ادامه',exact:true});
 await next.click();
 await dialog.getByLabel('این پیشنهاد برای چه کسانی است؟').selectOption(kind);
 return {dialog,next};
}

test('select all refuses shortened, duplicate and changed totals without losing an earlier choice',async({page})=>{
 const f=await fixture(page);
 const first={id:'one',name:'مشتری اول',completed:1,active_offers:0};
 let mode='short';
 await page.route('**/v1/provider/offer-audience?*',route=>{
  const cursor=new URL(route.request().url()).searchParams.get('cursor');
  const second=mode==='duplicate'?first:{...first,id:'two',name:'مشتری دوم'};
  return route.fulfill({json:{
   items:[cursor?second:first],next_cursor:cursor||mode==='short'?'':'two',
   total:cursor&&mode==='changed'?3:2
  }});
 });
 const {dialog}=await openAudience(page,'assigned');
 await dialog.getByRole('checkbox',{name:/مشتری اول/}).check();
 for(mode of ['short','duplicate','changed','valid']){
  await dialog.getByRole('button',{name:'انتخاب همهٔ نتایج فیلتر'}).click();
  if(mode==='valid')break;
  await expect(dialog.getByText('فهرست مخاطبان کامل دریافت نشد.')).toBeVisible();
  await expect(dialog.getByText(/۱ انتخاب‌شده/)).toBeVisible();
  await dialog.getByRole('button',{name:'تلاش دوباره'}).click();
  await expect(dialog.getByRole('checkbox',{name:/مشتری اول/})).toBeChecked();
 }
 await expect(dialog.getByText(/۲ انتخاب‌شده/)).toBeVisible();
 expect(f.writes).toEqual([]);
});

test('subscription loss while checking groups closes the offer editor without publishing',async({page})=>{
 const f=await fixture(page);
 let revoked=false;
 await page.route('**/v1/provider/offer-segments',route=>revoked
  ? route.fulfill({status:403,json:{code:'provider.subscription_required',message:'اشتراک فعال نیست'}})
  : route.fulfill({json:[{id:'seg',name:'گروه آزمایشی',count:1,version:1,client_ids:[]}]}));
 const {dialog,next}=await openAudience(page,'segment');
 await dialog.getByRole('checkbox',{name:/گروه آزمایشی/}).check();
 for(let i=0;i<3;i++)await next.click();
 revoked=true;
 await dialog.getByRole('button',{name:'انتشار پیشنهاد'}).click();
 await expect(page.getByRole('link',{name:/خرید، تمدید/})).toBeVisible();
 await expect(dialog).toHaveCount(0);
 expect(f.writes).toEqual([]);
});

test('a provider switch discards an in-flight audience read and selections',async({page})=>{
 const f=await fixture(page);
 let started=false,release!:()=>void;
 const wait=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/provider/offer-audience?*',async route=>{
  started=true;
  await wait;
  await route.fulfill({json:{items:[{...client,name:'مخاطب قبلی'}],total:1,next_cursor:''}});
 });
 const {dialog}=await openAudience(page,'assigned');
 await expect.poll(()=>started).toBe(true);
 await page.route('**/v1/provider/profile',route=>route.fulfill({json:{...profile('provider'),id:'other',name:'ارائه‌دهنده دوم'}}));
 await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'provider'}})));
 try {await expect(dialog).toHaveCount(0)} finally {release()}
 await expect(page.getByRole('button',{name:'ساخت پیشنهاد جدید'})).toBeEnabled();
 await expect(page.getByText('مخاطب قبلی')).toHaveCount(0);
 expect(f.writes).toEqual([]);
});

test('retrying a lost group save preserves the offer draft and never publishes it', async ({page}) => {
 const f = await fixture(page);
 const writes: {key:string;body:unknown}[] = [];
 await page.route('**/v1/provider/offer-segments', route => {
  const request = route.request();
  if (request.method() !== 'POST') return route.fallback();
  writes.push({key:request.headers()['idempotency-key'],body:request.postDataJSON()});
  return writes.length === 1 ? route.abort('failed') : route.fulfill({json:{id:'segment'}});
 });
 const {dialog} = await openAudience(page, 'assigned');
 await dialog.getByRole('checkbox',{name:/سارا آزمون/}).check();
 await dialog.getByText('ذخیرهٔ این انتخاب به عنوان گروه').click();
 await dialog.getByLabel('نام گروه').fill('گروه آزمایشی');
 await dialog.getByRole('button',{name:'ذخیرهٔ گروه مشتریان'}).click();
 const retry = dialog.getByRole('button',{name:'بررسی ذخیرهٔ گروه'});
 await expect(retry).toBeVisible();
 await expect(dialog.getByRole('button',{name:'ذخیرهٔ پیش‌نویس'})).toBeDisabled();
 await retry.click();
 await expect(dialog.getByText('گروه ذخیره شد.')).toBeVisible();
 await expect(dialog.getByRole('checkbox',{name:/سارا آزمون/})).toBeChecked();
 expect(writes).toHaveLength(2);
 expect(writes[0].key).toBeTruthy();
 expect(writes[1]).toEqual(writes[0]);
 expect(f.writes).toEqual([]);
});

for (const width of [320,390,1440]) test(`offer actions survive lost response and reload without implicit replay at ${width}`,async({page})=>{
 await page.setViewportSize({width,height:844});
 const f=await fixture(page);
 const offer:Offer={id:'off-original',business_id:workspace.id,version:9,definition:definition(),
  effective_status:'active',created_at:new Date().toISOString(),updated_at:new Date().toISOString(),performance};
 f.items.push(offer);
 const writes:{key:string;version:string;body:unknown;url:string}[]=[];
 await page.route('**/v1/provider/offers/*/actions',async route=>{
  const r=route.request();
  writes.push({key:r.headers()['idempotency-key'],version:r.headers()['if-match'],body:r.postDataJSON(),url:r.url()});
  if(writes.length===1){offer.version++;return route.abort('failed')}
  if(writes.length===2)return route.fulfill({status:429,json:{code:'limit',message:'بعداً بررسی کن',request_id:'fixture'}});
  return route.fulfill({json:offer});
 });
 await page.goto('/provider/offers/');
 const button=(name:string)=>page.getByRole('button',{name,exact:true});
 const retry=button('بررسی همان درخواست مدیریت');
 await button('کپی').click();
 await expect(retry).toBeEnabled();
 page.once('dialog',d=>void d.accept());
 await page.reload();
 await expect(button('کپی')).toBeDisabled();
 await expect(page.getByText(/نتیجهٔ کپی پیشنهاد/)).toContainText(offer.definition.name);
 expect(writes).toHaveLength(1);
 expect(writes[0].key).toBeTruthy();
 expect(writes[0].version).toBe('"9"');
 expect(writes[0].body).toEqual({action:'duplicate'});
 await retry.click();
 await expect(page.getByText('نتیجهٔ درخواست هنوز روشن نیست.',{exact:false})).toBeVisible();
 await retry.click();
 await expect(retry).toHaveCount(0);
 expect(writes).toEqual([writes[0],writes[0],writes[0]]);
 await page.reload();
 await expect(button('کپی')).toBeEnabled();
 await button('کپی').click();
 await expect.poll(()=>writes.length).toBe(4);
 expect(writes[3].key).not.toEqual(writes[0].key);
 expect(writes[3].version).toBe('"10"');
});

test('a saved segment draft cannot bypass audience review or publish an empty group',async({page})=>{
 const f=await fixture(page);
 f.items.push({id:'group-draft',business_id:workspace.id,version:1,
  definition:{...definition(),status:'draft',audience:'segment',segment_ids:['seg']},
  effective_status:'draft',created_at:new Date().toISOString(),updated_at:new Date().toISOString(),performance});
 const mutations:string[]=[];
 await page.route('**/v1/provider/offer-segments',r=>r.fulfill({json:[{id:'seg',name:'گروه خالی',version:1,count:0,client_ids:[]}]}));
 await page.route('**/v1/provider/offers/group-draft**',r=>{mutations.push(r.request().method());return r.abort()});
 await page.goto('/provider/offers/');
 await page.getByRole('button',{name:'بررسی گروه و انتشار'}).click();
 const dialog=page.getByRole('dialog');
 const next=dialog.getByRole('button',{name:'ادامه',exact:true});
 for(let i=0;i<4;i++)await next.click();
 await dialog.getByRole('button',{name:'انتشار پیشنهاد'}).click();
 await expect(dialog.getByText(/گروه مشتریان تغییر کرده/)).toBeVisible();
 expect(mutations).toEqual([]);
});
