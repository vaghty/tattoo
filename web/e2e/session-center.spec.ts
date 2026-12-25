import {expect,test,type Page} from '@playwright/test';
import {premiumFixture} from './helpers/premium-fixture';
import type {SessionDevice} from '../lib/api/contract';

type Realm='customer'|'provider';
const id=(n:number)=>'ses_0'+n.toString(32).toUpperCase().replace(/I/g,'J').replace(/L/g,'M').padStart(25,'0');
const row=(n:number,name:string,current=false):SessionDevice=>({id:id(n),name,version:3,current,created_at:'2026-12-24T09:00:00Z',last_authenticated_at:'2026-12-25T06:00:00Z',expires_at:'2027-01-24T09:00:00Z',push_registered:current});
async function open(page:Page,realm:Realm) {
 await premiumFixture(page);
 await page.context().addCookies([{name:realm+'_csrf',value:'fixture',url:'http://127.0.0.1:18084/'}]);
 await page.setViewportSize({width:320,height:844});
}
const realmURL=(realm:Realm)=>realm==='customer'?'/account/':'/provider/account/';
const section=(page:Page)=>page.getByRole('region',{name:'مدیریت نشست‌های حساب'});
const device=(page:Page,name:string)=>section(page).getByRole('listitem').filter({hasText:name});
async function disclosure(page:Page){await page.getByText('دستگاه‌ها و نشست‌های فعال',{exact:true}).click();await expect(section(page)).toBeVisible()}
for(const realm of ['customer','provider'] as const) test(realm+' lazy sessions, rename, cancel and confirm remote exit',async({page})=>{
 await open(page,realm);
 let rows=[row(3,'گوشی فعلی',true),row(2,'رایانه دفتر')];
 const hits:{method:string;path:string;version?:string;body?:unknown}[]=[];
 await page.route(/\/v1\/(customer|provider)\/auth\/sessions(?:[/?]|$)/,route=>{
  const req=route.request(),u=new URL(req.url()),method=req.method();
  const path='/v1/'+realm+'/auth/sessions';hits.push({method,path:u.pathname,version:req.headers()['if-match'],body:method==='PATCH'?req.postDataJSON():undefined});
  if(!u.pathname.startsWith(path))return route.abort();
  if(method==='PATCH'){const selected=rows.find(v=>u.pathname===path+'/'+v.id)!;rows=rows.map(v=>v.id===selected.id?{...v,name:req.postDataJSON().name,version:v.version+1}:v);return route.fulfill({json:rows.find(v=>v.id===selected.id)})}
  if(method==='DELETE'){rows=rows.filter(v=>u.pathname!==path+'/'+v.id);return route.fulfill({status:204,body:''})}
  return route.fulfill({json:{items:rows,next_cursor:''}});
 });
 await page.goto(realmURL(realm));await expect(page.getByText('دستگاه‌ها و نشست‌های فعال',{exact:true})).toBeVisible();expect(hits).toHaveLength(0);
 await disclosure(page);await expect(device(page,'گوشی فعلی').getByText('این دستگاه')).toBeVisible();
 await expect(device(page,'گوشی فعلی').getByRole('button',{name:'خروج از دستگاه',exact:true})).toHaveCount(0);
 await expect(device(page,'رایانه دفتر').getByText('ثبت نشده',{exact:true})).toBeVisible();
 await device(page,'گوشی فعلی').getByRole('button',{name:'ویرایش نام'}).click();
 const dialog=page.getByRole('dialog');await expect(dialog.getByRole('heading',{name:'ویرایش نام نشست'})).toBeVisible();
 await dialog.getByLabel('نام نشست').fill('تلفن من');await dialog.getByRole('button',{name:'ذخیره نام نشست'}).click();
 await expect(device(page,'تلفن من')).toBeVisible();await expect(section(page).getByRole('status').filter({hasText:'نام نشست ذخیره شد.'})).toBeVisible();
 const patch=hits.filter(v=>v.method==='PATCH');expect(patch).toEqual([{method:'PATCH',path:'/v1/'+realm+'/auth/sessions/'+id(3),version:'"3"',body:{name:'تلفن من'}}]);
 await device(page,'رایانه دفتر').getByRole('button',{name:'خروج از دستگاه'}).click();await dialog.getByRole('button',{name:'انصراف'}).click();
 expect(hits.filter(v=>v.method==='DELETE')).toHaveLength(0);
 await device(page,'رایانه دفتر').getByRole('button',{name:'خروج از دستگاه'}).click();await dialog.getByRole('button',{name:'تأیید خروج از دستگاه'}).click();
 await expect(device(page,'رایانه دفتر')).toHaveCount(0);await expect(device(page,'تلفن من').getByText('این دستگاه')).toBeVisible();
 expect(hits.filter(v=>v.method==='DELETE')).toEqual([{method:'DELETE',path:'/v1/'+realm+'/auth/sessions/'+id(2),version:undefined,body:undefined}]);
 expect(hits.every(v=>v.path.startsWith('/v1/'+realm+'/auth/sessions'))).toBe(true);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
});

test('bulk requires recent login, no OTP request, then same-key explicit reconciliation',async({page})=>{
 await open(page,'customer');
 let rows=[row(3,'گوشی فعلی',true),row(2,'رایانه دفتر')],mode:'stepup'|'unknown'|'success'='stepup';
 const keys:string[]=[];let otp=0;
 await page.route(/\/v1\/customer\/auth\/otp\//,route=>{otp++;return route.abort()});
 await page.route(/\/v1\/customer\/auth\/sessions(?:[/?]|$)/,route=>{
  const req=route.request();
  if(req.method()!=='POST')return route.fulfill({json:{items:rows,next_cursor:''}});
  keys.push(req.headers()['idempotency-key']??'');expect(req.postDataJSON()).toEqual({});
  if(mode==='stepup')return route.fulfill({status:409,json:{code:'auth.reauthentication_required',message:'ورود دوباره لازم است.',request_id:'fixture'}});
  if(mode==='unknown')return route.abort();
  rows=rows.filter(v=>v.current);return route.fulfill({json:{revoked_count:1}});
 });
 await page.goto('/account/');await disclosure(page);
 const bulk=section(page).getByRole('button',{name:'خروج از همهٔ نشست‌های دیگر'}),dialog=page.getByRole('dialog');
 await bulk.click();await dialog.getByRole('button',{name:'تأیید خروج از سایر نشست‌ها'}).click();
 await expect(section(page).getByRole('alert')).toContainText('رمز یک‌بارمصرف');expect(keys).toHaveLength(1);expect(otp).toBe(0);
 mode='unknown';await bulk.click();await dialog.getByRole('button',{name:'تأیید خروج از سایر نشست‌ها'}).click();
 await expect(section(page).getByRole('alert')).toContainText('نتیجهٔ درخواست مشخص نیست');expect(keys).toHaveLength(2);expect(keys[1]).not.toBe(keys[0]);
 await section(page).getByRole('button',{name:'بررسی فهرست نشست‌ها'}).click();
 const retry=section(page).getByRole('button',{name:'پیگیری همان درخواست قبلی'});
 await expect(retry).toBeVisible();expect(keys).toHaveLength(2);
 mode='success';await retry.click();await expect(dialog.getByText('همهٔ نشست‌های فعال دیگر در همان لحظه (حتی نشست جدید)',{exact:false})).toBeVisible();await dialog.getByRole('button',{name:'تأیید پیگیری همان درخواست'}).click();
 await expect(section(page).getByRole('status').filter({hasText:'تأیید شد.'})).toBeVisible();
 await expect(device(page,'رایانه دفتر')).toHaveCount(0);expect(keys).toHaveLength(3);expect(keys[2]).toBe(keys[1]);expect(keys[2]).toMatch(/^[0-9a-f-]{36}$/);expect(otp).toBe(0);
});

test('bulk is disabled on incomplete roster and ambiguous changed roster permits no same-command replay',async({page})=>{
 await open(page,'customer');
 const n=(v:number)=>'ses_0'+v.toString().padStart(25,'0');
 let rows:SessionDevice[]=Array.from({length:31},(_,i)=>({...row(1,'نشست '+(31-i),i===30),id:n(31-i)}));
 let post=0;
 await page.route(/\/v1\/customer\/auth\/sessions(?:[/?]|$)/,route=>{
  const req=route.request(),url=new URL(req.url());
  if(req.method()==='POST'){post++;rows=[{...row(1,'نشست تازه'),id:n(32)},...rows];return route.abort()}
  const before=url.searchParams.get('before');const eligible=before?rows.filter(v=>v.id<before):rows,items=eligible.slice(0,30);
  return route.fulfill({json:{items,next_cursor:eligible.length>30?items.at(-1)!.id:''}});
 });
 await page.goto('/account/');await disclosure(page);
 const bulk=section(page).getByRole('button',{name:'خروج از همهٔ نشست‌های دیگر'});
 await expect(bulk).toBeDisabled();await section(page).getByRole('button',{name:'نشست‌های بیشتر'}).click();await expect(bulk).toBeEnabled();
 await bulk.click();await page.getByRole('dialog').getByRole('button',{name:'تأیید خروج از سایر نشست‌ها'}).click();await expect(section(page).getByRole('alert')).toContainText('نتیجهٔ درخواست مشخص نیست');
 await section(page).getByRole('button',{name:'بررسی فهرست نشست‌ها'}).click();await section(page).getByRole('button',{name:'نشست‌های بیشتر'}).click();
 await expect(section(page).getByText('نشست تازه',{exact:true})).toBeVisible();await expect(section(page).getByRole('button',{name:'پیگیری همان درخواست قبلی'})).toHaveCount(0);await expect(bulk).toBeDisabled();
 await expect(section(page).getByRole('button',{name:'بررسی شد؛ تصمیم تازه می‌گیرم'})).toBeEnabled();expect(post).toBe(1);
});

test('rename conflict requires fresh roster; unknown individual exit only reconciles by read',async({page})=>{
 await open(page,'customer');
 let rows=[row(3,'گوشی فعلی',true),row(2,'رایانه دفتر')];
 let patches=0,deletes=0;
 await page.route(/\/v1\/customer\/auth\/sessions(?:[/?]|$)/,route=>{
  const req=route.request();
  if(req.method()==='PATCH'){
   patches++;expect(req.headers()['if-match']).toBe('"3"');
   rows=rows.map(v=>v.id===id(2)?{...v,name:'نام تازه رایانه',version:4}:v);
   return route.fulfill({status:412,json:{code:'auth.session_version_conflict',message:'نشست تغییر کرده است.',request_id:'fixture'}});
  }
  if(req.method()==='DELETE'){deletes++;rows=rows.filter(v=>v.id!==id(2));return route.abort()}
  return route.fulfill({json:{items:rows,next_cursor:''}});
 });
 await page.goto('/account/');await disclosure(page);
 const dialog=page.getByRole('dialog');
 await device(page,'رایانه دفتر').getByRole('button',{name:'ویرایش نام'}).click();await dialog.getByLabel('نام نشست').fill('نام پیشنهادی');await dialog.getByRole('button',{name:'ذخیره نام نشست'}).click();
 await expect(section(page).getByRole('alert')).toContainText('اطلاعات نشست تغییر کرده است');
 await expect(device(page,'رایانه دفتر')).toHaveCount(0);expect(patches).toBe(1);
 await section(page).getByRole('button',{name:'بررسی فهرست نشست‌ها'}).click();await expect(device(page,'نام تازه رایانه')).toBeVisible();
 await device(page,'نام تازه رایانه').getByRole('button',{name:'خروج از دستگاه'}).click();await dialog.getByRole('button',{name:'تأیید خروج از دستگاه'}).click();
 await expect(section(page).getByRole('alert')).toContainText('نتیجهٔ درخواست مشخص نیست');expect(deletes).toBe(1);
 await section(page).getByRole('button',{name:'بررسی فهرست نشست‌ها'}).click();
 await expect(section(page).getByRole('status')).toContainText('این نشست دیگر در فهرست نشست‌های فعال نیست.');
 await expect(device(page,'گوشی فعلی').getByText('این دستگاه')).toBeVisible();expect(patches).toBe(1);expect(deletes).toBe(1);
});


test('invalid timestamps never render as plausible session dates, a valid refresh recovers',async({page})=>{
 await open(page,'customer');
 let rows=[{...row(3,'گوشی فعلی',true),created_at:'1',expires_at:'2026-02-29T00:00:00Z'}];
 let reads=0;
 await page.route(/\/v1\/customer\/auth\/sessions(?:[/?]|$)/,route=>{
  expect(route.request().method()).toBe('GET');reads++;return route.fulfill({json:{items:rows,next_cursor:''}});
 });
 await page.goto('/account/');await disclosure(page);
 await expect(section(page).getByRole('alert')).toContainText('فهرست نشست‌ها دریافت نشد');
 await expect(section(page).locator('time')).toHaveCount(0);
 expect(reads).toBe(1);
 rows=[{...row(3,'گوشی فعلی',true),created_at:'2024-02-29T12:30:59.123456789+03:30'}];
 await section(page).getByRole('button',{name:'بررسی فهرست نشست‌ها'}).click();
 await expect(device(page,'گوشی فعلی')).toBeVisible();
 await expect(device(page,'گوشی فعلی').locator('time')).toHaveCount(3);
 await expect(device(page,'گوشی فعلی').locator('time').first()).toHaveAttribute('datetime',rows[0].created_at);
 expect(reads).toBe(2);
});
