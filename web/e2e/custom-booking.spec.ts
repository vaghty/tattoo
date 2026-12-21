import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';

const requestID='breq_custom_fixture';
const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGOY66QIAAKAAQFUR7M4AAAAAElFTkSuQmCC','base64');

async function observeRevoke(page:Page, original:string|null){
 await page.evaluate(url=>{
  const revoke=URL.revokeObjectURL.bind(URL);
  URL.revokeObjectURL=value=>{
   revoke(value);
   if(value===url)document.documentElement.dataset.previewRevoked='true';
  };
 },original);
}

async function install(page:Page){
 if(process.env.PLAYWRIGHT_EXPORT==='1'){
  await page.route('**/*',async route=>{
   if(route.request().url().startsWith('blob:'))return route.continue();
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
 const workspace={id:'biz_fixture',username:'arad_barber',business_type:'salon',published:true,version:1,document:{custom_requests_enabled:true,name:'آتلیه آراد',owner_name:'آراد',address:'تهران، یوسف‌آباد',neighborhood:'تهران',services:[],week:[],exceptions:[]}};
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
    details={...details,revision:details.revision+1,state:'offered',proposal:{...base,duration_minutes:body.duration_minutes,total_rial:body.total_rial??'',deposit_rial:deposit,prepayment_rial:deposit,remaining_rial:String(BigInt(body.total_rial??'0')-BigInt(deposit))}};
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

async function offer(page:Page,priced=true){
 await page.goto('/provider/calendar/?request='+requestID);
 await expect(page.getByText('طرح سفارشی با اندازه مشخص')).toBeVisible();
 if(priced)await page.getByLabel('قیمت کل (تومان)').fill('۲۵۰۰۰۰');
 await page.getByLabel('مدت انجام (دقیقه)').fill('75');
 await expect(page.getByLabel(/بیعانه/)).toHaveCount(0);
 await expect(page.getByLabel('روز و ساعت مشخص پیشنهاد بده')).not.toBeChecked();
 await page.getByRole('button',{name:'ارسال پیشنهاد'}).click();
 await expect(page.getByText(/پیشنهاد آمادهٔ بررسی/)).toBeVisible();
}

test('standalone custom request, private preview, free slot and confirmation',async({page})=>{
 await page.setViewportSize({width:390,height:844});
 const {writes}=await install(page);
 await submit(page,true);
 const status=page.locator('.request-summary[role=status]');
 await expect(status).toHaveAttribute('data-state','requested');
 await expect(status).toContainText('هنوز نوبتی ثبت نشده');
 await expect(page.getByText('زمان نوبت',{exact:true})).toHaveCount(0);
 expect(writes[0].body).toContain('name="note"');
 expect(writes[0].body).toContain('name="attachment"');
 expect(writes[0].body).not.toContain('service_id');
 await page.goto('/provider/');
 const inbox=page.getByRole('region',{name:'درخواست‌های اختصاصی'});
 await expect(inbox.getByRole('link',{name:/مشتری آزمون/})).toBeVisible();
 await inbox.getByRole('link',{name:/مشتری آزمون/}).click();
 await expect(page.getByRole('img',{name:'عکس ۱'})).toBeVisible();
 await offer(page);
 expect(writes[1].body).toMatchObject({action:'offer',total_rial:'2500000',duration_minutes:75});
 expect(writes[1].body).not.toHaveProperty('date');
 await page.goto('/booking/?request='+requestID);
 const confirm=page.getByRole('button',{name:'تأیید نهایی نوبت'});
 await expect(status).toHaveAttribute('data-state','offered');
 await expect(status).toContainText('تا تأیید نهایی');
 await expect(confirm).toBeDisabled();
 await page.getByLabel('ساعت آزاد').selectOption('10:00');
 await confirm.click();
 await expect(page.getByRole('link',{name:'مشاهدهٔ رسید نوبت'})).toBeVisible();
 await expect(status).toHaveAttribute('data-state','confirmed');
 await expect(status).toContainText('نوبت قطعی شد');
 await expect(page.getByText('مهلت پاسخ (تهران)')).toHaveCount(0);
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

test('customer confirms an unpriced offer without checkout',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 await offer(page,false);
 await page.goto('/booking/?request='+requestID);
 await page.getByLabel('ساعت آزاد').selectOption('10:00');
 await page.getByRole('button',{name:'تأیید نهایی نوبت'}).click();
 await expect(page.getByText('قیمت با هماهنگی')).toBeVisible();
 await expect(page.getByText(/بیعانه|کیف پول|پرداخت/)).toHaveCount(0);
 await expect(page.getByRole('link',{name:'مشاهدهٔ رسید نوبت'})).toHaveAttribute('href','/booking/?id=apt_custom_fixture');
 expect(writes.map(r=>r.path)).toHaveLength(3);
 expect(writes[1].body).not.toHaveProperty('deposit_rial');
 expect(writes[1].body).not.toHaveProperty('total_rial');
});

test('customer can reject quoted terms without creating an appointment',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 await offer(page,false);
 await page.goto('/booking/?request='+requestID);
 await page.getByRole('button',{name:'رد پیشنهاد',exact:true}).click();
 await expect(page.getByText('درخواست رد شد',{exact:true})).toBeVisible();
 expect(writes[2].body).toMatchObject({action:'decline',revision:1});
 expect(writes[2].body).not.toHaveProperty('start');
 await expect(page.getByRole('link',{name:'رفتن به پرداخت نوبت'})).toHaveCount(0);
});

test('studio reference and answers stay private through offer acceptance at 360px',async({page})=>{
 await page.setViewportSize({width:360,height:800});
 const {writes}=await install(page);
 await page.route('**/v1/public/businesses/arad_barber',route=>route.fulfill({json:{
  id:'biz_fixture',username:'arad_barber',published:true,business_type:'tattoo',version:7,
  document:{name:'آتلیه آراد',owner_name:'آراد',address:'تهران',neighborhood:'تهران',services:[],week:[],exceptions:[],
   studio_form:{version:6,confirmed:true,questions:[{id:'size',kind:'short',label:'اندازه تقریبی',required:true}]}}
 }}));
 await page.goto('/business/@arad_barber');
 await page.getByRole('link',{name:'ارسال طرح'}).click();
 await page.getByLabel('توضیحات درخواست').fill('شنبه عصر');
 const submitButton=page.getByRole('button',{name:'ارسال درخواست',exact:true});
 await expect(submitButton).toBeDisabled();
 await page.getByLabel(/تصویر طرح یا نمونه/).setInputFiles({name:'reference.png',mimeType:'image/png',buffer:png});
 await expect(page.getByAltText('پیش‌نمایش خصوصی')).toBeVisible();
 const replace=page.getByLabel('جایگزینی تصویر طرح');
 const preview=page.getByAltText('پیش‌نمایش خصوصی');
 const original=await preview.getAttribute('src');
 await observeRevoke(page,original);
 await expect(replace).toHaveAccessibleDescription(/آتلیه آراد.*عمومی/);
 expect(original).toMatch(/^blob:/);
 expect(await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage]))).not.toContain('reference.png');
 await replace.setInputFiles([]);
 await expect(preview).toHaveAttribute('src',original!);
 await replace.setInputFiles({name:'invalid.mp3',mimeType:'audio/mpeg',buffer:png});
 await expect(page.getByText(/یک تصویر PNG یا JPEG تا/)).toBeVisible();
 await expect(preview).toHaveAttribute('src',original!);
 await replace.setInputFiles({name:'second.png',mimeType:'image/png',buffer:png});
 await expect(preview).not.toHaveAttribute('src',original!);
 await expect(page.locator('html')).toHaveAttribute('data-preview-revoked','true');
 // A rejected fetch and an HTTP error both deny the previous preview.
 await expect.poll(()=>page.evaluate(url=>fetch(url!).then(r=>!r.ok,()=>true),original)).toBe(true);
 await page.getByRole('button',{name:'حذف تصویر طرح'}).click();
 await expect(preview).toHaveCount(0);
 await expect(submitButton).toBeDisabled();
 await page.getByLabel(/تصویر طرح یا نمونه/).setInputFiles({name:'reference.png',mimeType:'image/png',buffer:png});
 await submitButton.click();
 expect(writes).toHaveLength(0);
 await page.getByLabel(/اندازه تقریبی/).fill('private-size-123');
 expect(await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage]))).not.toContain('private-size-123');
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1)).toBe(true);
 if(process.env.BRIEF_SCREENSHOT)await page.screenshot({path:process.env.BRIEF_SCREENSHOT,fullPage:true});
 await page.route('**/v1/customer/booking-requests/custom',route=>route.fulfill({
  status:413,json:{code:'booking_request.attachment_invalid',message:'too large'}
 }),{times:1});
 await submitButton.click();
 await expect(page.getByText(/تصویر پذیرفته نشد/)).toBeVisible();
 await expect(submitButton).toBeDisabled();
 await expect(page.getByLabel(/اندازه تقریبی/)).toHaveValue('private-size-123');
 await page.getByLabel(/تصویر طرح یا نمونه/).setInputFiles({name:'smaller.png',mimeType:'image/png',buffer:png});
 await submitButton.click();
 await expect(page).toHaveURL(new RegExp('request='+requestID));
 expect(writes[0].body).toContain('"version":6');
 expect(writes[0].body).toContain('"size":"private-size-123"');
 expect(writes[0].body).toContain('name="attachment"; filename="attachment"');
 expect(writes[0].body).not.toContain('reference.png');
 await offer(page,false);
 await page.goto('/booking/?request='+requestID);
 await page.getByLabel('ساعت آزاد').selectOption('10:00');
 await page.getByRole('button',{name:'تأیید نهایی نوبت'}).click();
 await expect(page.getByRole('link',{name:'مشاهدهٔ رسید نوبت'})).toBeVisible();
 await expect(page.getByText(/بیعانه|کیف پول|پرداخت/)).toHaveCount(0);
 expect(writes[2].body).toMatchObject({action:'accept',revision:1,start:'10:00'});
});

test('stale studio brief preserves compatible answers and image but requires review',async({page})=>{
 await page.setViewportSize({width:320,height:800});
 await install(page);
 let version=1,posts=0;
 await page.route('**/v1/public/businesses/arad_barber',route=>route.fulfill({json:{
  id:'biz_fixture',username:'arad_barber',published:true,business_type:'tattoo',version,
  document:{name:'آتلیه آراد',owner_name:'آراد',address:'تهران',neighborhood:'تهران',services:[],week:[],exceptions:[],
   studio_form:{version,confirmed:true,questions:[{id:'size',kind:'short',label:'اندازه تقریبی',required:true},{id:'style',kind:'short',label:version===1?'سبک':'رنگ',required:true}]}}
 }}));
 await page.route('**/v1/customer/booking-requests/custom',route=>{
  posts++;version++;
  return route.fulfill({status:412,json:{code:'shop.version_conflict',message:'نسخه عوض شد',request_id:'fixture'}});
 });
 await page.goto('/booking/?business=arad_barber&custom=1');
 await page.getByLabel('توضیحات درخواست').fill('شنبه');
 const upload=page.getByLabel(/تصویر طرح یا نمونه/);
 await upload.setInputFiles({name:'sample.png',mimeType:'image/png',buffer:png});
 await page.getByLabel(/اندازه تقریبی/).fill('۱۲');
 await page.getByLabel('سبک',{exact:false}).fill('خطی');
 await page.getByRole('button',{name:'ارسال درخواست',exact:true}).click();
 await expect(page.getByLabel('رنگ',{exact:false})).toHaveValue('');
 await expect(page.getByLabel(/اندازه تقریبی/)).toHaveValue('۱۲');
 await expect(page.getByAltText('پیش‌نمایش خصوصی')).toBeVisible();
 await expect(page.getByText(/پرسش‌ها تغییر کرده/)).toBeVisible();
 expect(posts).toBe(1);
});


test('private attachment failures retry the read without resubmitting or exposing the API URL',async({page})=>{
 const {writes}=await install(page);
 let reads=0;
 const referrals:string[]=[];
 await page.route('**/attachments/batt_photo',route=>{
  referrals.push(route.request().headers().referer??'');
  reads++;
  if(reads===1)return route.fulfill({status:403,body:''});
  if(reads===2)return route.fulfill({contentType:'text/html',body:'not an image'});
  if(reads===3)return route.fulfill({status:206,contentType:'image/png',body:png});
  if(reads===4)return route.fulfill({contentType:'image/jpeg',body:png});
  if(reads===5)return route.fulfill({contentType:'image/png',body:png.subarray(0,8)});
  return route.fulfill({contentType:'image/png',body:png});
 });
 await submit(page,true);
 const retry=page.getByRole('button',{name:'تلاش دوباره برای عکس ۱'});
 await expect(retry).toBeVisible();
 await expect(page.locator('.custom-media img')).toHaveCount(0);
 for(let count=2;count<=5;count++){
  await retry.click();
  await expect.poll(()=>reads).toBe(count);
  await expect(retry).toBeVisible();
  await expect(page.locator('.custom-media a')).toHaveCount(0);
 }
 await retry.click();
 const photo=page.getByRole('img',{name:'عکس ۱'});
 await expect(photo).toBeVisible();
 await expect(photo).toHaveAttribute('src',/^blob:/);
 await expect(page.locator('.custom-media a')).toHaveAttribute('href',/^blob:/);
 expect(referrals).toEqual(Array(6).fill(''));
 expect(writes).toHaveLength(1);
});

test('wrong request receipt cannot display a private note or fetch its attachment',async({page})=>{
 await install(page);
 let reads=0;
 await page.route('**/attachments/*',route=>{reads++;return route.abort()});
 await page.route('**/v1/customer/booking-requests/'+requestID,route=>route.fulfill({json:{
  id:'breq_other',note:'unexpected-private-note',attachments:[{id:'batt_photo',mime:'image/png'}],
 }}));
 await page.goto('/booking/?request='+requestID);
 await expect(page.getByText('اطلاعات این درخواست در دسترس نیست.')).toBeVisible();
 await expect(page.getByText('unexpected-private-note')).toHaveCount(0);
 expect(reads).toBe(0);
});

test('changing customer clears the studio image, answers and note before another submission',async({page})=>{
 const {writes}=await install(page);
 await page.route('**/v1/public/businesses/arad_barber',route=>route.fulfill({json:{
  id:'biz_fixture',username:'arad_barber',published:true,business_type:'tattoo',version:7,
  document:{name:'آتلیه آراد',studio_form:{version:6,confirmed:true,questions:[{id:'size',kind:'short',label:'اندازه تقریبی',required:true}]}}
 }}));
 await page.goto('/booking/?business=arad_barber&custom=1');
 const submitButton=page.getByRole('button',{name:'ارسال درخواست',exact:true});
 await expect(submitButton).toBeVisible();
 const note=page.getByLabel('توضیحات درخواست'), size=page.getByLabel(/اندازه تقریبی/);
 await note.fill('private-note-a');
 await size.fill('private-answer-a');
 await page.getByLabel(/تصویر طرح یا نمونه/).setInputFiles({name:'actor-a.png',mimeType:'image/png',buffer:png});
 const image=page.getByAltText('پیش‌نمایش خصوصی');
 await expect(image).toBeVisible();
 const original=await image.getAttribute('src');
 expect(original).toMatch(/^blob:/);
 await observeRevoke(page,original);
 await expect(submitButton).toBeEnabled();
 await page.route('**/v1/customer/profile',route=>route.fulfill({json:{
  id:'other_customer',realm:'customer',name:'مشتری دوم',phone:'+989100000001',version:1,csrf_token:'other',memberships:[],test_mode:true,
 }}));
 await page.evaluate(()=>window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm:'customer'}})));
 await expect(note).toHaveValue('');
 await expect(size).toHaveValue('');
 await expect(image).toHaveCount(0);
 await expect(submitButton).toBeDisabled();
 await expect(page.locator('html')).toHaveAttribute('data-preview-revoked','true');
 // A rejected fetch and an HTTP error both deny the previous preview.
 await expect.poll(()=>page.evaluate(url=>fetch(url!).then(r=>!r.ok,()=>true),original)).toBe(true);
 expect(writes).toEqual([]);
});

test('studio portfolio restores focus and never offers salon services without an active form', async ({page}) => {
  await page.setViewportSize({width:320,height:640});
  const {writes} = await install(page);
  await page.route('**/v1/public/businesses/arad_barber', route => route.fulfill({json:{
    id:'biz_fixture', username:'arad_barber', published:true, business_type:'tattoo',
    document:{name:'آتلیه آراد', bio:'نمونه'.repeat(60), services:[], week:[], exceptions:[], studio_form:{confirmed:false, questions:[]}}
  }}));
  await page.route('**/v1/public/content?*', route => route.fulfill({json:{items:[
    {id:'post1',kind:'post',media_id:'photo1',caption:'طرح برگ'},
    {id:'post2',kind:'post',media_id:'photo2',caption:'طرح قدیمی',archived:true}
  ]}}));
  await page.goto('/business/@arad_barber');
  await expect(page.getByText('فعلاً امکان ارسال طرح وجود ندارد.')).toBeVisible();
  const post = page.getByRole('button',{name:'طرح برگ'});
  await expect(post).toBeVisible();
  await expect(page.getByRole('button',{name:'طرح قدیمی'})).toHaveCount(0);
  await expect(page.locator('a[href*="/booking/"]')).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);
  await post.click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(post).toBeFocused();
  expect(writes).toEqual([]);
});

for (const variant of [{published:false,business_type:'tattoo'}, {published:true,business_type:'unknown'}]) {
  test('public profile hides unsupported or unpublished content ' + variant.business_type, async ({page}) => {
    await install(page);
    let feeds = 0;
    await page.route('**/v1/public/businesses/arad_barber', route => route.fulfill({json:{
      ...variant, id:'biz_fixture', username:'arad_barber', document:{name:'آتلیه آراد', services:[], week:[], exceptions:[]}
    }}));
    await page.route('**/v1/public/content?*', route => { feeds++; return route.fulfill({json:{items:[]}}); });
    await page.goto('/business/@arad_barber');
    await expect(page.getByRole('heading',{name:'این صفحه در دسترس نیست'})).toBeVisible();
    await expect(page.getByText('آتلیه آراد')).toHaveCount(0);
    expect(feeds).toBe(0);
  });
}

test('custom command survives double submit, an empty success and a busy server without replacing the key', async ({page})=>{
 const {writes}=await install(page);
 const keys:string[]=[];
 await page.route('**/v1/customer/booking-requests/custom', async route=>{
  keys.push(route.request().headers()['idempotency-key']);
  if(keys.length===1)return route.fulfill({status:204});
  if(keys.length===2)return route.fulfill({status:409,json:{code:'command.in_flight'}});
  return route.fallback();
 });
 await page.goto('/booking/?business=arad_barber&custom=1');
 const note=page.getByLabel('توضیحات درخواست');
 await note.fill('طرح سفارشی با اندازه مشخص');
 await page.locator('form.custom-request-form').evaluate((node:HTMLFormElement)=>{
  node.requestSubmit();
  node.requestSubmit();
 });
 const retry=page.getByRole('button',{name:'بررسی وضعیت'});
 await expect(retry).toBeVisible();
 await expect(note).toBeDisabled();
 expect(keys).toHaveLength(1);
 await retry.click();
 await expect(retry).toBeVisible();
 await retry.click();
 await expect(page).toHaveURL(new RegExp('request='+requestID));
 expect(keys[0]).toBeTruthy();
 expect(keys).toEqual(Array(3).fill(keys[0]));
 expect(writes).toHaveLength(1);
});

test('offer deadline disables decisions while open and rechecks the server with a read only',async({page})=>{
 const {writes}=await install(page);
 await page.clock.install({time:new Date('2026-12-20T10:00:00Z')});
 let reads=0;
 const quote={business_name:'آتلیه آراد',address:'تهران',services:[],duration_minutes:45,date:'2027-01-01',start:'10:00'};
 await page.route('**/v1/customer/booking-requests/'+requestID,route=>route.fulfill({json:{
  id:requestID,version:2,revision:1,kind:'custom',state:++reads===1?'offered':'expired',timeline:[],
  quote,proposal:quote,expires_at:'2026-12-20T10:01:00Z'
 }}));
 await page.goto('/booking/?request='+requestID);
 const accept=page.getByRole('button',{name:'تأیید نهایی نوبت'});
 await expect(accept).toBeEnabled();
 await page.clock.fastForward(61000);
 await expect(accept).toHaveCount(0);
 await expect(page.getByRole('button',{name:'رد پیشنهاد'})).toHaveCount(0);
 await page.getByRole('button',{name:'بررسی دوبارهٔ پیشنهاد'}).click();
 await expect(page.getByText('مهلت درخواست تمام شد',{exact:true})).toBeVisible();
 expect(reads).toBe(2);
 expect(writes).toEqual([]);
});

test('decline retry survives a timeout and throttling without requiring a proposal or changing the key',async({page})=>{
 const {writes}=await install(page);
 await submit(page);
 const attempts:{key:string,body:string|null}[]=[];
 await page.route('**/v1/provider/booking-requests/*/respond',route=>{
  const req=route.request();
  attempts.push({key:req.headers()['idempotency-key'],body:req.postData()});
  if(attempts.length===1)return route.abort('failed');
  if(attempts.length===2)return route.fulfill({status:429,json:{code:'busy'}});
  return route.fallback();
 });
 await page.goto('/provider/calendar/?request='+requestID);
 const decline=page.getByRole('button',{name:'رد درخواست',exact:true});
 await decline.click();
 const retry=page.locator('.provider-requests .request-state button');
 await retry.click();
 await expect.poll(()=>attempts.length).toBe(2);
 await expect(decline).toBeDisabled();
 await retry.click();
 await expect(page.getByText('درخواست رد شد',{exact:false})).toBeVisible();
 expect(attempts[0].key).toBeTruthy();
 expect(attempts).toEqual(Array(3).fill(attempts[0]));
 expect(writes[1].body).toMatchObject({action:'decline'});
});

test('unusable private attachment metadata does not create media elements or send a read',async({page})=>{
 await install(page);
 let reads=0;
 await page.route('**/v1/customer/booking-requests/'+requestID,route=>route.fulfill({json:{
  id:requestID,kind:'custom',state:'requested',timeline:[],quote:{address:'تهران'},expires_at:'2035-09-10T12:00:00Z',
  attachments:[{id:'..',mime:'image/png'},{id:'a',mime:'text/plain'},{id:'b',mime:null}]
 }}));
 await page.route('**/attachments/**',route=>{reads++;return route.abort()});
 await page.goto('/booking/?request='+requestID);
 const media=page.getByLabel('پیوست‌های خصوصی');
 await expect(media.getByText('این پیوست قابل نمایش نیست.')).toHaveCount(3);
 await expect(media.locator('img,video,audio,a')).toHaveCount(0);
 expect(reads).toBe(0);
});
