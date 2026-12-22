import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

const origin='https://arad.vaghty.test';
const site={apex_origin:'https://vaghty.test',tenant_base_domain:'vaghty.test',request_origin:origin,tenant:true,business_id:'biz_arad',username:'arad',tenant_origin:origin,profile_url:origin+'/',booking_url:origin+'/booking/?business=arad'};
const service={id:'hair',name:'کوتاهی مو',price_rial:'1000000',duration_minutes:30,deposit_percent:20,archived:false};

async function fixture(page:Page, lapsed = false){
  const servedSite = lapsed ? { ...site, tenant_origin: undefined, profile_url: 'https://vaghty.test/business/@arad' } : site;
  const calls:string[]=[],errors:string[]=[];
  page.on('console',message=>{if(message.type()==='error' && /hydrat|did not match/i.test(message.text()))errors.push(message.text())});
  page.on('pageerror',error=>errors.push(error.message));
  await page.route('**/*',async route=>{
    const url=new URL(route.request().url()),path=url.pathname;
    if(path.startsWith('/v1/')){
      calls.push(url.origin+path);
      const send=(json:unknown,status=200)=>route.fulfill({json,status});
      if(path==='/v1/public/businesses/arad')return send({id:'biz_arad',username:'arad',published:true,version:1,document:{name:'آرایشگاه آراد',owner_name:'آراد',bio:'وقتت برای خودت',address:'تهران، ونک',neighborhood:'ونک',services:[service],week:[],exceptions:[]}});
      if(path==='/v1/public/content')return send({avatar_media_id:'',version:1,items:[]});
      if(path.endsWith('/availability'))return send({date:url.searchParams.get('date'),duration_minutes:30,slots:[{start:'10:00',end:'10:30'}]});
      if(path==='/v1/customer/profile')return send({id:'customer_fixture',realm:'customer',name:'علی',phone:'+989120000000',version:1,csrf_token:'fixture',memberships:[],test_mode:true});
      if(path==='/v1/customer/bookings/apt_fixture')return send({id:'apt_fixture',status:'completed',quote:{business_id:'biz_arad',username:'arad',business_name:'آرایشگاه آراد',address:'ونک',date:'2026-10-18',start:'10:00',starts_at:'2026-10-18T06:30:00Z',ends_at:'2026-10-18T07:00:00Z',services:[service],duration_minutes:30,total_rial:'1000000',prepayment_rial:'200000',deposit_rial:'200000',guarantee_rial:'0',due_now_rial:'200000',remaining_rial:'800000',mock_payment:false},payment_mode:'wallet',payment_status:'paid',hold_expires_at:null,created_at:'2026-10-18T06:00:00Z'});
      if(path==='/v1/customer/bookings/apt_fixture/money')return send({total_rial:'1000000',online_rial:'200000',offline_rial:'0',settlement_requested:true,available_rial:'1000000',payments_enabled:true,refunds_enabled:true,pending_payment:null});
      // A global wallet read is deliberately unavailable on a tenant surface.
      return send({code:'request.not_found',message:'پیدا نشد',request_id:'fixture'},404);
    }
    let assetPath=path==='/'?'/business/':path;
    const file=resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out','.'+assetPath+(assetPath.endsWith('/')?'index.html':''));
    if(!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out')+'/'))return route.abort();
    const types:Record<string,string>={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.woff2':'font/woff2','.png':'image/png','.txt':'text/plain'};
    try{
      let body=await readFile(file);
      if(extname(file)==='.html')body=Buffer.from(body.toString().replace('</head>','<script id="vaghty-site" type="application/json">'+JSON.stringify(servedSite)+'</script></head>'));
      return route.fulfill({body,contentType:types[extname(file)]??'application/octet-stream'});
    }catch{return route.fulfill({status:404,body:''})}
  });
  return {calls,errors};
}

test('tenant root renders its business and starts a booking on the same host without early OTP',async({page})=>{
  const f=await fixture(page);
  await page.setViewportSize({width:390,height:844});
  await page.goto(origin+'/');
  await expect(page.getByRole('heading',{name:'آرایشگاه آراد',exact:true})).toBeVisible();
  await expect(page.getByRole('link',{name:'بازگشت به کسب‌وکارها'})).toHaveAttribute('href','https://vaghty.test/discover/');
  for(const path of ['landing','discover','wallet','account']) await expect(page.locator('.business-footer a[href="https://vaghty.test/'+path+'/"]')).toHaveCount(1);
  await page.locator('.business-actions').getByRole('link',{name:'رزرو نوبت'}).click();
  await expect(page).toHaveURL(origin+'/booking/?business=arad');
  await expect(page.getByRole('heading',{name:'چه خدماتی می‌خواهی؟'})).toBeVisible();
  await page.getByRole('checkbox').first().check();
  await page.getByRole('button',{name:'انتخاب زمان',exact:true}).click();
  await expect(page.getByRole('button',{name:/10:00/})).toBeVisible();
  await page.goBack();
  await expect(page.getByRole('checkbox').first()).toBeChecked();
  await page.goBack();
  await expect(page).toHaveURL(origin+'/');
  await expect(page.getByRole('heading',{name:'آرایشگاه آراد',exact:true})).toBeVisible();
  expect(f.calls.some(path=>path.includes('/v1/customer/'))).toBe(false);
  expect(f.calls.some(path=>path.includes('/view'))).toBe(false);
  expect(f.calls.every(path=>path.startsWith(origin))).toBe(true);
  expect(f.errors).toEqual([]);
});

test('tenant receipt uses scoped funding data and links global wallet to apex',async({page})=>{
  const f=await fixture(page);
  await page.goto(origin+'/booking/?id=apt_fixture');
  const funds=page.locator('.booking-funds');
  await expect(funds.getByRole('button',{name:'تأیید پرداخت از کیف پول',exact:true})).toHaveCount(0);
  await expect(funds.getByRole('link',{name:'مشاهدهٔ نوبت‌های من'})).toHaveAttribute('href','https://vaghty.test/wallet/');
  await expect(funds.getByText('اعتبار اضافه برای کیف پول (اختیاری)')).toHaveCount(0);
  expect(f.calls.some(path=>path.endsWith('/v1/customer/wallet'))).toBe(false);
  expect(f.errors).toEqual([]);
});


test('receipt remains usable after Pro lapse and points back to the Basic profile',async({page})=>{
  const f=await fixture(page,true);
  await page.setViewportSize({width:320,height:780});
  await page.goto(origin+'/booking/?id=apt_fixture');
  await expect(page.getByRole('link',{name:'بازگشت به صفحهٔ آرایشگاه'})).toHaveAttribute('href','https://vaghty.test/business/@arad');
  await expect(page.locator('.booking-funds').getByRole('link',{name:'مشاهدهٔ نوبت‌های من'})).toHaveAttribute('href','https://vaghty.test/wallet/');
  expect(f.calls.every(path=>path.startsWith(origin))).toBe(true);
  expect(f.errors).toEqual([]);
});
