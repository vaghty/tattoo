import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

const requestID='breq_custom_fixture';
const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVQIHWP4z8DwHwAFgAI/ScLttAAAAABJRU5ErkJggg==','base64');

async function install(page:Page){
 if(process.env.PLAYWRIGHT_EXPORT==='1'){
  await page.route('**/*',async route=>{
   let path=new URL(route.request().url()).pathname;
   if(path.startsWith('/v1/'))return route.fallback();
   if(path.startsWith('/business/@'))path='/business/';
   const dir=resolve(process.env.PLAYWRIGHT_EXPORT_DIR??'out');
   const file=resolve(dir,'.'+path+(path.endsWith('/')?'index.html':''));
   if(!file.startsWith(dir+'/'))return route.abort();
   const types:Record<string,string>={'.html':'text/html','.js':'text/javascript','.css':'text/css','.svg':'image/svg+xml','.png':'image/png','.woff2':'font/woff2'};
   try{return await route.fulfill({body:await readFile(file),contentType:types[extname(file)]??'application/octet-stream'})}
   catch{return await route.fulfill({status:404,body:''})}
  });
 }
 const workspace={id:'biz_fixture',username:'arad_barber',published:true,version:1,document:{name:'آتلیه آراد',owner_name:'آراد',address:'تهران، یوسف‌آباد',neighborhood:'تهران',services:[],week:[],exceptions:[]}};
 const base={username:workspace.username,business_id:workspace.id,business_name:workspace.document.name,address:workspace.document.address,services:[],date:'',start:'',duration_minutes:0,total_rial:'',deposit_rial:'',prepayment_rial:'',remaining_rial:''};
 const writes:{path:string;body:any;key:string}[]=[];
 let details:any=null;
 type Fields={version:number;revision:number;action:string;total_rial?:string;duration_minutes?:number;deposit_rial?:string;date?:string;start?:string};
 await page.route('**/v1/**',async route=>{
  const req=route.request(),url=new URL(req.url()),path=url.pathname,realm=path.split('/')[2];
  const send=(json:any,status=200)=>route.fulfill({status,json});
  if(path.endsWith('/notifications/stream'))return route.abort();
  if(req.method()==='POST'&&path.endsWith('/booking-requests/custom')){
   const body=req.postData()??'';
   writes.push({path,body,key:req.headers()['idempotency-key']});
   details={id:requestID,version:1,revision:0,kind:'custom',state:'requested',quote:base,timeline:[],note:'طرح سفارشی با اندازه مشخص',customer_name:'مشتری آزمون',expires_at:'2035-09-10T12:00:00Z',attachments:body.includes('filename=')?[{id:'batt_photo',mime:'image/png',size_bytes:png.length}]:[]};
   return send({id:requestID,version:1});
  }
  if(req.method()==='POST'&&path.endsWith('/respond')){
   const body=req.postDataJSON() as Fields;
   writes.push({path,body,key:req.headers()['idempotency-key']});
   if(!details||details.version!==body.version)return send({code:'booking_request.revision_changed',message:'پیشنهاد تغییر کرد',request_id:'fixture'},409);
   details={...details,version:details.version+1};
   if(body.action==='offer'){
    const deposit=body.deposit_rial??'0';
    details={...details,revision:details.revision+1,state:'offered',proposal:{...base,duration_minutes:body.duration_minutes,total_rial:body.total_rial,deposit_rial:deposit,prepayment_rial:deposit,remaining_rial:String(BigInt(body.total_rial??'0')-BigInt(deposit))}};
   }else if(body.action==='decline'){details={...details,state:'declined'}}
   else if(body.action==='cancel'){details={...details,state:'cancelled'}}
   else if(body.action==='accept'){details={...details,state:details.proposal.deposit_rial==='0'?'confirmed':'payment_pending',booking_id:'apt_custom_fixture'}}
   return send({id:requestID,version:details.version,booking_id:details.booking_id});
  }
  if(path.endsWith('/attachments/batt_photo'))return route.fulfill({contentType:'image/png',body:png});
  if(path.endsWith('/slots'))return send({date:url.searchParams.get('date'),duration_minutes:details.proposal.duration_minutes,slots:[{start:'10:00',end:'11:15'}]});
  if(path.endsWith('/booking-requests/'+requestID))return send(details);
  if(path.endsWith('/booking-requests'))return send({items:details?[{...details,note:undefined,attachments:undefined}]:[],next_cursor:''});
  if(path.endsWith('/profile'))return send({id:realm+'_fixture',realm,name:realm==='customer'?'مشتری آزمون':'آراد',phone:'+989100000000',version:1,csrf_token:'csrf-test',memberships:[],test_mode:true});
  if(path===('/v1/public/businesses/'+workspace.username)||path.endsWith('/workspace'))return send(workspace);
  if(path.endsWith('/view'))return route.fulfill({status:204});
  if(path.endsWith('/home'))return send({workspace,date:url.searchParams.get('date'),generated_at:new Date().toISOString(),summary:{total:0,remaining:0,completed:0,cancelled:0,scheduled_rial:'0',outstanding_rial:'0',working_minutes:0,booked_minutes:0,online_bookings:0},stats:{income_rial:'0',clients:0,profile_views:0},calendar:{appointments:[],free:[]},week:[]});
  if(path.endsWith('/content'))return send({items:[],avatar_media_id:'',version:1});
  return send({items:[],next_cursor:'',unread_count:0});
 });
 return {writes};
}

async function submit(page:Page,withFile=false){
 await page.goto('/business/@arad_barber');
 await expect(page.getByRole('heading',{name:'آتلیه آراد'})).toBeVisible();
 await expect(page.getByText('هنوز خدمتی برای رزرو منتشر نشده است.')).toBeVisible();
 await page.getByRole('link',{name:'درخواست سرویس اختصاصی',exact:true}).click();
 await page.getByLabel('توضیحات درخواست').fill('طرح سفارشی با اندازه مشخص');
 if(withFile){
  await page.getByText('عکس، ویدیو یا ویس (اختیاری)').click();
  await expect(page.getByLabel('گرفتن عکس')).toHaveAttribute('capture','environment');
  await expect(page.getByLabel('گرفتن ویدیو')).toHaveAttribute('capture','environment');
  await expect(page.getByRole('button',{name:'ضبط ویس'})).toBeVisible();
  await page.getByLabel('پیوست فایل').setInputFiles({name:'sample.png',mimeType:'image/png',buffer:png});
  await expect(page.getByText('sample.png')).toBeVisible();
 }
 await page.getByRole('button',{name:'ارسال درخواست',exact:true}).click();
 await expect(page).toHaveURL(new RegExp('request='+requestID));
 await expect(page.getByText('در انتظار پاسخ کسب‌وکار',{exact:true})).toBeVisible();
}

async function offer(page:Page,deposit?:string){
 await page.goto('/provider/calendar/?request='+requestID);
 await expect(page.getByText('طرح سفارشی با اندازه مشخص')).toBeVisible();
 await page.getByLabel('قیمت کل (تومان)').fill('250000');
 await page.getByLabel('مدت انجام (دقیقه)').fill('75');
 if(deposit)await page.getByLabel('بیعانه (تومان)').fill(deposit);
 await expect(page.getByLabel('روز و ساعت مشخص پیشنهاد بده')).not.toBeChecked();
 await page.getByRole('button',{name:'ارسال پیشنهاد'}).click();
 await expect(page.getByText(/پیشنهاد آمادهٔ بررسی/)).toBeVisible();
}

test('standalone custom request, private preview, free slot and confirmation',async({page})=>{
 await page.setViewportSize({width:390,height:844});
 const {writes}=await install(page);
 await submit(page,true);
 expect(writes[0].body).toContain('name="note"');
 expect(writes[0].body).toContain('name="attachment"');
 expect(writes[0].body).not.toContain('service_id');
 await page.goto('/');
 const inbox=page.getByRole('region',{name:'درخواست‌های اختصاصی'});
 await expect(inbox.getByRole('link',{name:/مشتری آزمون/})).toBeVisible();
 await inbox.getByRole('link',{name:/مشتری آزمون/}).click();
 await expect(page.getByRole('img',{name:'عکس ۱'})).toBeVisible();
 await offer(page);
 expect(writes[1].body).toMatchObject({action:'offer',total_rial:'2500000',duration_minutes:75});
 expect(writes[1].body).not.toHaveProperty('date');
 await page.goto('/booking/?request='+requestID);
 const confirm=page.getByRole('button',{name:'تأیید نهایی نوبت'});
 await expect(confirm).toBeDisabled();
 await page.getByLabel('ساعت آزاد').selectOption('10:00');
 await confirm.click();
 await expect(page.getByRole('link',{name:'مشاهدهٔ رسید نوبت'})).toBeVisible();
 expect(writes[2].body).toMatchObject({action:'accept',revision:1,start:'10:00'});
});

test('description-only intake and provider can decline without a quote',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 expect(writes[0].body).not.toContain('filename=');
 await page.goto('/provider/calendar/?request='+requestID);
 await page.getByRole('button',{name:'رد درخواست',exact:true}).click();
 await expect(page.getByText(/درخواست رد شد/)).toBeVisible();
 expect(writes[1].body).toMatchObject({action:'decline',revision:0});
 expect(writes[1].body).not.toHaveProperty('total_rial');
});

test('customer accepts with deposit and uses the ordinary payment receipt',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 await offer(page,'50000');
 await page.goto('/booking/?request='+requestID);
 await page.getByLabel('ساعت آزاد').selectOption('10:00');
 await page.getByRole('button',{name:'تأیید زمان و ادامهٔ پرداخت'}).click();
 await expect(page.getByRole('link',{name:'رفتن به پرداخت نوبت'})).toHaveAttribute('href','/booking/?id=apt_custom_fixture');
 expect(writes.map(r=>r.path)).toHaveLength(3);
 expect(writes[1].body).toHaveProperty('deposit_rial','500000');
});

test('customer can reject quoted terms without creating an appointment',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 await offer(page,'50000');
 await page.goto('/booking/?request='+requestID);
 await page.getByRole('button',{name:'رد پیشنهاد',exact:true}).click();
 await expect(page.getByText('درخواست رد شد',{exact:true})).toBeVisible();
 expect(writes[2].body).toMatchObject({action:'decline',revision:1});
 expect(writes[2].body).not.toHaveProperty('start');
 await expect(page.getByRole('link',{name:'رفتن به پرداخت نوبت'})).toHaveCount(0);
});
