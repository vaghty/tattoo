import { expect,test,type Page } from '@playwright/test';
import { premiumFixture,workspace } from './helpers/premium-fixture';
async function fixture(page:Page){
 await page.setViewportSize({width:360,height:800});await premiumFixture(page);
 const state={online:true,service:'اصلاح نمونهٔ اول',version:1};const writes:string[]=[];
 await page.route('**/logo.svg',r=>!state.online&&r.request().method()==='HEAD'?r.abort('internetdisconnected'):r.fallback());
 await page.route('**/v1/**',async r=>{
  const path=new URL(r.request().url()).pathname;
  if(r.request().method()!=='GET')writes.push(path);
  if(!state.online)return r.abort('internetdisconnected');
  if(/^\/v1\/(provider|customer)\/profile$/.test(path)){
   const realm=path.includes('provider')?'provider':'customer';
   return r.fulfill({json:{id:'test-'+realm,realm,name:'کاربر آزمایشی',phone:'secret-phone',version:1,csrf_token:'secret-fake',test_mode:true,
    memberships:realm==='provider'?[{business_id:workspace.id,location_id:'loc',practitioner_id:'member'}]:[]}});
  }
  if(path==='/v1/provider/subscription')return r.fulfill({json:{business_id:workspace.id,status:'active',effective:true,server_now:'2026-12-20T13:00:00Z',effective_until:'2026-12-21T13:00:00Z'}});
  if(path==='/v1/provider/workspace')return r.fulfill({json:{...workspace,version:state.version,document:{...workspace.document,services:[{...workspace.document.services[0],name:state.service}]}}});
  if(path==='/v1/customer/booking-requests')return r.fulfill({headers:{'X-Vaghty-View-Owner':'test-customer'},json:{items:[],next_cursor:''}});
  if(path==='/v1/customer/bookings')return r.fulfill({headers:{'X-Vaghty-View-Owner':'test-customer'},json:{items:[{id:'secret-booking',service_name:'private-customer-service',status:'confirmed',starts_at:'2026-12-04T10:00:00Z',total_rial:'999900'}]}});
  return r.fallback();
 });
 const network=async(value:boolean)=>{state.online=value;await page.evaluate(on=>{Object.defineProperty(navigator,'onLine',{configurable:true,get:()=>on});window.dispatchEvent(new Event(on?'online':'offline'))},value)};
 return {state,network,writes};
}
test('mobile: account-scoped services are read-only offline; foreground data is replaced after reconnect',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/services/');await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible();
 await f.network(false);const preview=page.getByTestId('offline-read-panel');await expect(preview).toContainText(f.state.service);await expect(preview).toContainText('آخرین دریافت');await expect(preview.getByRole('button')).toHaveCount(1);await expect(page.getByRole('button',{name:'افزودن خدمت'})).toHaveCount(0);await expect(preview).not.toContainText(workspace.document.address);
 f.state.version=2;f.state.service='خدمت به‌روز';await f.network(true);await expect(preview).toHaveCount(0);await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible();
 await f.network(false);await expect(preview).toContainText(f.state.service);
 await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'provider'}})));
 await expect(preview).not.toContainText(f.state.service);await expect(preview).toContainText('اطلاعات آفلاین قابل نمایش نیست');expect(f.writes).toEqual([]);
});
test('a same-account foreground hint replaces the clean live catalogue revision without a command',async({page})=>{
 const f=await fixture(page);await page.goto('/provider/services/');await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible();
 f.state.version=2;f.state.service='نسخهٔ دوم خدمت';await page.waitForTimeout(4100);
 await page.evaluate(()=>window.dispatchEvent(new Event('barbers-notifications-refresh')));
 await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible({timeout:10000});expect(f.writes).toEqual([]);
});
test('customer wallet offline shows prior aggregate counts, never names, balance or payment action',async({page})=>{
 const f=await fixture(page);await page.goto('/wallet/');await expect(page.getByText('private-customer-service',{exact:true})).toBeVisible();await f.network(false);
 const preview=page.getByTestId('offline-read-panel');await expect(preview).toContainText('نوبت‌های من');await expect(preview).toContainText('۱ فعال');await expect(preview).not.toContainText(/private-customer-service|secret-booking|موجودی قابل استفاده|999900/);await expect(page.getByRole('button',{name:'افزایش اعتبار'})).toHaveCount(0);expect(f.writes).toEqual([]);
});
test('cold restart can show public directory, never presume a private actor',async({page})=>{
 const f=await fixture(page);await page.goto('/discover/');await expect(page.getByRole('heading',{name:workspace.document.name})).toBeVisible();
 const retained=await page.evaluate(()=>localStorage.getItem('vaghty-public-directory-1'));expect(retained).toContain(workspace.document.name);expect(retained).not.toContain(workspace.document.owner_name);expect(retained).not.toContain('price_rial');
 f.state.online=false;await page.reload();const publicIndex=page.getByLabel('فهرست عمومی ذخیره‌شده');await expect(publicIndex.getByRole('heading',{name:workspace.document.name})).toBeVisible();await expect(publicIndex.getByRole('button')).toHaveCount(0);await expect(publicIndex.getByRole('link')).toHaveCount(0);
 await page.goto('/provider/services/');await expect(page.getByTestId('offline-read-panel')).toContainText('اطلاعات آفلاین قابل نمایش نیست');expect(f.writes).toEqual([]);
});

test('customer history links to appointments without balance reads or payment actions',async({page})=>{
 await fixture(page);
 const calls:string[]=[];
 page.on('request',req=>{if(/\/v1\/customer\/(wallet|payments)/.test(req.url())) calls.push(req.url())});
 await page.goto('/wallet/?action=topup');
 const link=page.locator('#bookings a').filter({hasText:'private-customer-service'});
 await expect(link).toHaveAttribute('href',/\/booking\/\?id=/);
 await page.getByRole('button',{name:/به‌روزرسانی نوبت/}).click();
 await expect(page.locator('.money-page form')).toHaveCount(0);
 expect(calls).toEqual([]);
});

async function restore(page: Page) {
 await page.evaluate(()=>{
  window.dispatchEvent(new PageTransitionEvent('pagehide',{persisted:true}));
  window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true}));
 });
}

test('cached provider page stays concealed between successful profile and denied subscription',async({page})=>{
 const f=await fixture(page);
 await page.goto('/provider/services/');
 const service=page.getByRole('heading',{name:f.state.service,exact:true});
 await expect(service).toBeVisible();
 let release!:()=>void, reads=0;
 const pending=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/provider/workspace',async route=>{
  reads++;
  await pending;
  await route.fulfill({status:403,json:{code:'provider.subscription_required',message:'اشتراک فعال نیست',request_id:'fixture'}});
 });
 await restore(page);
 try {
  await expect.poll(()=>reads).toBe(1);
  await expect(service).not.toBeVisible();
  await expect(page.getByRole('button',{name:'افزودن خدمت'})).toHaveCount(0);
  await expect(page.locator('.provider-header-business')).toHaveCount(0);
 } finally { release(); }
 await expect(page.getByRole('link',{name:/خرید، تمدید/})).toBeVisible();
 await f.network(false);
 await expect(page.getByTestId('offline-read-panel').filter({hasText:f.state.service})).toHaveCount(0);
 expect(f.writes).toEqual([]);
});

test('a later restore supersedes an interrupted provider workspace read',async({page})=>{
 const f=await fixture(page);
 await page.goto('/provider/services/');
 const old=page.getByRole('heading',{name:f.state.service,exact:true});
 await expect(old).toBeVisible();
 let release!:()=>void,reads=0;
 const blocked=new Promise<void>(resolve=>{release=resolve});
 await page.route('**/v1/provider/workspace',async route=>{
  if(++reads!==1)return route.fallback();
  await blocked;
  await route.fulfill({json:workspace});
 });
 await restore(page);
 try {
  await expect.poll(()=>reads).toBe(1);
  await expect(old).not.toBeVisible();
  f.state.version=3;f.state.service='خدمت پس از بازیابی';
  await restore(page);
  await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible();
 } finally { release(); }
 await f.network(false);
 await expect(page.getByTestId('offline-read-panel')).toContainText(f.state.service);
 expect(f.writes).toEqual([]);
});

test('mixed public directory expires on the open offline page without exposing live booking actions',async({page})=>{
 const f=await fixture(page);
 await page.route('**/v1/public/businesses?*',route=>f.state.online?route.fulfill({json:[
  {...workspace,business_type:'salon'},
  {...workspace,id:'studio-b',business_type:'tattoo',username:'studio_b',document:{...workspace.document,name:'استودیوی دوم'}},
 ]}):route.abort('internetdisconnected'));
 await page.goto('/discover/');
 await expect(page.getByRole('heading',{name:'استودیوی دوم'})).toBeVisible();
 f.state.online=false;
 await page.clock.install();
 await page.reload();
 const list=page.getByLabel('فهرست عمومی ذخیره‌شده');
 await expect(list.getByRole('heading',{name:workspace.document.name})).toBeVisible();
 const studio=list.getByRole('article').filter({hasText:'استودیوی دوم'});
 await expect(studio).toContainText('نمونه‌کار و مشاوره');
 await expect(studio).not.toContainText(workspace.document.services[0].name);
 await expect(list.locator('a,button')).toHaveCount(0);
 await page.clock.fastForward(24*60*60*1000+1000);
 await expect(list).toHaveCount(0);
 expect(f.writes).toEqual([]);
});

test('unproven request ownership prevents offline hub disclosure', async ({page}) => {
 const f=await fixture(page);
 await page.route('**/v1/customer/booking-requests?*',route=>route.fulfill({json:{
   items:[{id:'secret-request',state:'offered',quote:{business_name:'private-studio'}}],next_cursor:''
 }}));
 await page.goto('/wallet/');
 await expect(page.getByText('private-studio')).toBeVisible();
 await expect(page.getByText('private-customer-service')).toBeVisible();
 await f.network(false);
 const preview=page.getByTestId('offline-read-panel');
 await expect(preview).toContainText('اطلاعات آفلاین قابل نمایش نیست');
 await expect(preview).not.toContainText(/private-studio|private-customer-service|secret-request|۱ فعال/);
 expect(f.writes).toEqual([]);
});

test('a provider without subscription proof can work live but cannot open private offline data',async({page})=>{
 const f=await fixture(page);
 let checks=0;
 await page.route('**/v1/provider/subscription',r=>{checks++;return r.fulfill({status:503,json:{code:'unavailable'}})});
 await page.goto('/provider/services/');
 await expect(page.getByRole('heading',{name:f.state.service,exact:true})).toBeVisible();
 await expect.poll(()=>checks).toBe(1);
 await f.network(false);
 const preview=page.getByTestId('offline-read-panel');
 await expect(preview).toContainText('اطلاعات آفلاین قابل نمایش نیست');
 await expect(preview).not.toContainText(f.state.service);
 expect(f.writes).toEqual([]);
});

test('explicit foreign owner attestation cannot disclose online booking contents',async({page})=>{
 const f=await fixture(page);
 let reads=0;
 await page.route('**/v1/customer/bookings',route=>{
   reads++;
   return route.fulfill({headers:{'X-Vaghty-View-Owner':'other-customer'},json:{items:[{id:'foreign-booking',service_name:'foreign-private-service',status:'confirmed',starts_at:'2026-12-04T10:00:00Z',total_rial:'999900'}]}});
 });
 await page.goto('/wallet/');
 await expect.poll(()=>reads).toBeGreaterThan(0);
 await expect(page.getByText('foreign-private-service')).toHaveCount(0);
 await f.network(false);
 await expect(page.getByTestId('offline-read-panel').filter({hasText:'foreign-private-service'})).toHaveCount(0);
 expect(f.writes).toEqual([]);
});
