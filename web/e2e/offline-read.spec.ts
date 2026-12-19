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
  if(path==='/v1/provider/workspace')return r.fulfill({json:{...workspace,version:state.version,document:{...workspace.document,services:[{...workspace.document.services[0],name:state.service}]}}});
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
