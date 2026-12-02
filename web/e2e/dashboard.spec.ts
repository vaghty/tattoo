import {test,expect,type Page} from '@playwright/test';
import {resolve,extname} from 'node:path';
import {readFile} from 'node:fs/promises';
test.use({serviceWorkers:'block'});
test.beforeEach(async ({ page }) => {
  if (process.env.PLAYWRIGHT_EXPORT !== '1') return;
  const out = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out');
  await page.route('**/*', async route => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path.startsWith('/v1/')) return route.fallback();
    const suffix = path.endsWith('/') ? (request.headers().rsc ? 'index.txt' : 'index.html') : '';
    const file = resolve(out, '.' + decodeURIComponent(path) + suffix);
    if (!file.startsWith(out + '/')) return route.abort();
    const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/x-component', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2', '.json': 'application/json' };
    try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] || 'application/octet-stream' }); }
    catch { await route.fulfill({ status: 404, body: '' }); }
  });
});
async function fixture(page:Page,paginate=false,generatedAt?:string){
 const date=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Tehran'}).format(new Date());
 const workspace={id:'s1',username:'arad_barber',version:1,published:true,document:{name:'آرایشگاه آراد',services:[{id:'s1',name:'کوتاهی مو',price_rial:'3000000',duration_minutes:30,archived:false}],week:[{day:0,intervals:[{start:'09:00',end:'18:00'}]}],exceptions:[]}};
 const notices=[{id:'n1',kind:'booking.confirmed',title:'یک رزرو تازه داری',body:'نوبت علی رضایی ثبت شد.',href:'/provider/calendar/?date='+date+'&appointment=a1',created_at:new Date().toISOString(),read_at:null as string|null},{id:'n2',kind:'future.kind',title:'خبر تازهٔ دفتر',body:'جزئیات این خبر را ببین.',href:'https://evil.invalid/',created_at:new Date().toISOString(),read_at:null as string|null}];
 const calls:{path:string;body:unknown}[]=[];let count=1;
 await page.route('**/v1/**',async route=>{const url=new URL(route.request().url()),path=url.pathname;const body=route.request().postDataJSON();calls.push({path,body});const send=(json:unknown)=>route.fulfill({json});if(path.endsWith('/notifications/stream'))return route.abort();if(path.endsWith('/profile'))return send({id:'p1',realm:'provider',name:'آراد',phone:'+989120000000',version:1,csrf_token:'test',memberships:[],test_mode:true});if(path.endsWith('/workspace'))return send(workspace);if(path.endsWith('/calendar/range'))return send({days:[{date,spans:[{start:'00:00',end:'24:00',state:'closed'}],appointments:[]}]});if(path.endsWith('/home'))return send({workspace,date,generated_at:generatedAt??new Date().toISOString(),revision:String(count),calendar:{date,appointments:[{id:'a1',client_id:'c1',client_name:'علی رضایی',service_name:'کوتاهی مو',service_id:'s1',price_rial:'3000000',starts_at:date+'T11:00:00+03:30',ends_at:date+'T11:30:00+03:30',status:'confirmed',version:1,payment_mode:'mock'}],free:[{start:'12:00',end:'18:00'}]},stats:{clients:1,completed:0,in_progress:0,income_rial:'0',profile_views:8},summary:{total:count,remaining:count,completed:0,cancelled:0,scheduled_rial:'3000000',outstanding_rial:'0',working_minutes:540,booked_minutes:30,free_minutes:360,online_bookings:1},week:[{date,appointments:1,completed:0,income_rial:'0'}]});if(path.endsWith('/notifications/read')){for(const n of notices)if(body.all||body.ids.includes(n.id))n.read_at=new Date().toISOString();return send({unread_count:notices.filter(n=>!n.read_at).length})}if(path.endsWith('/notifications'))return send({items:url.searchParams.get('unread')==='1'?notices.filter(n=>!n.read_at):paginate?(url.searchParams.get('before')?notices.slice(1):notices.slice(0,1)):notices,unread_count:notices.filter(n=>!n.read_at).length,next_cursor:paginate&&!url.searchParams.get('before')?'cursor-1':''});if(path.endsWith('/notification-devices'))return send({devices:[],mock_enabled:false});return send({items:[],next_cursor:''})});return{calls,update:()=>{count++;workspace.document.name='آرایشگاه تازه'},addNotice:()=>{const notice={id:'n3',kind:'system.test',title:'اعلان آزمایشی',body:'اعلان به همهٔ دستگاه‌ها رسید.',href:'/',created_at:new Date().toISOString(),read_at:null};notices.push(notice);return notice}};
}
test('notification drawer is keyboard usable, filters unread and marks all read',async({page},info)=>{await fixture(page);await page.setViewportSize({width:390,height:844});await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();const dialog=page.getByRole('dialog');await expect(dialog.getByText('یک رزرو تازه داری')).toBeVisible();await page.screenshot({path:info.outputPath('inbox-390.png')});await dialog.getByRole('button',{name:'خوانده‌نشده',exact:true}).click();await expect(dialog.getByText('خبر تازهٔ دفتر')).toBeVisible();await dialog.getByRole('button',{name:'خواندن همه'}).click();await expect(dialog.getByRole('heading',{name:'همه را دیده‌ای'})).toBeVisible();await page.keyboard.press('Escape');await expect(dialog).not.toBeVisible();await expect(page.getByRole('button',{name:'اعلان‌ها',exact:true})).toBeFocused()});
test('notification click marks read before taking provider to exact appointment',async({page})=>{const f=await fixture(page);await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();await page.getByRole('button',{name:/یک رزرو تازه داری/}).click();await expect(page).toHaveURL(/\/provider\/calendar\/\?date=.*&appointment=a1/);expect(f.calls.some(c=>c.path.endsWith('/notifications/read')&&JSON.stringify(c.body).includes('n1'))).toBe(true)});
test('future notification kind cannot navigate off site',async({page})=>{await fixture(page);await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();await page.getByRole('button',{name:/خبر تازهٔ دفتر/}).click();await expect(page).toHaveURL(/\/$/);expect(new URL(page.url()).hostname).not.toBe('evil.invalid')});
test('home updates on notification signal and keeps simulated money out of actual receipts',async({page})=>{const f=await fixture(page);await page.goto('/');await expect(page.locator('.dh-overview')).toContainText('۱نوبت امروز');await expect(page.locator('.dh-money-value')).toHaveText('۰');await expect(page.locator('.dh-money')).toContainText('۳۰۰٬۰۰۰');f.update();await page.evaluate(()=>window.dispatchEvent(new Event('barbers-notifications-refresh')));await expect(page.locator('.dh-overview')).toContainText('۲نوبت امروز');await expect(page.getByRole('heading',{name:'آرایشگاه تازه',exact:true})).toBeVisible();await page.getByText('مرور ۷ روز اخیر',{exact:true}).click();await expect(page.locator('.dh-week table')).toBeVisible();await page.getByRole('link',{name:'مشاهده و شروع خدمت'}).click();await expect(page).toHaveURL(/appointment=a1/)});

test('weekly performance switches metrics and the agenda links to full history', async ({ page }) => {
  await fixture(page);
  await page.goto('/');
  const week = page.getByRole('region', { name: 'عملکرد ۷ روز اخیر' });
  await expect(week.getByRole('group', { name: 'تعداد نوبت‌های هر روز' }).getByRole('link', { name: /۱ نوبت$/ })).toBeVisible();
  await week.getByRole('button', { name: 'دریافتی', exact: true }).click();
  await expect(week.getByRole('button', { name: 'دریافتی', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await expect(week.getByRole('group', { name: 'دریافتی روزانه' }).getByRole('link', { name: /۰ تومان$/ })).toBeVisible();
  await page.getByRole('link', { name: 'سوابق نوبت‌ها', exact: true }).click();
  await expect(page).toHaveURL(/\/provider\/calendar\/history\/$/);
  await expect(page.getByRole('heading', { name: 'تاریخچهٔ نوبت‌ها', exact: true })).toBeVisible();
});

test('a cached open interval only offers a future booking start', async ({ page }) => {
  const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Tehran' }).format(new Date());
  await page.clock.setFixedTime(new Date(date + 'T17:15:00+03:30'));
  await fixture(page, false, date + 'T11:55:00+03:30');
  await page.goto('/');
  const capacity = page.getByRole('region', { name: 'ظرفیت امروز' });
  await expect(capacity.getByRole('link', { name: /ثبت نوبت در بازهٔ آزاد/ })).toHaveAttribute('href', /start=17%3A20/);
  await expect(capacity).toContainText('۴۰ دقیقه');
});

test('inbox pagination keeps earlier items and active filter remains usable',async({page})=>{await fixture(page,true);await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();const dialog=page.getByRole('dialog');await dialog.getByRole('button',{name:'همه',exact:true}).click();await expect(dialog.getByText('یک رزرو تازه داری')).toBeVisible();await dialog.getByRole('button',{name:'اعلان‌های بیشتر'}).click();await expect(dialog.getByText('یک رزرو تازه داری')).toBeVisible();await expect(dialog.getByText('خبر تازهٔ دفتر')).toBeVisible()});
test('expired session removes the open notification portal on return',async({page})=>{await fixture(page);await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();await expect(page.getByRole('dialog')).toBeVisible();await page.route('**/v1/provider/profile',route=>route.fulfill({status:401,json:{code:'auth.session_expired',message:'وارد شوید',request_id:'test'}}));await page.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));await expect(page.locator('.hero')).toBeVisible();await expect(page.getByRole('dialog')).toHaveCount(0);await expect(page.locator('.dh-home')).toHaveCount(0)});

test('mock notification action sends idempotency key and refreshes the inbox on a small phone',async({page},info)=>{const f=await fixture(page);await page.setViewportSize({width:320,height:844});let key='';await page.route('**/v1/provider/notification-devices',route=>route.fulfill({json:{devices:[],mock_enabled:true}}));await page.route('**/v1/provider/notifications/test',route=>{key=route.request().headers()['idempotency-key'];return route.fulfill({json:{notification:f.addNotice(),devices:2}})});await page.goto('/');await page.getByRole('button',{name:'اعلان‌ها، ۲ خوانده‌نشده'}).click();await page.getByRole('button',{name:'افزودن دستگاه'}).click();await page.getByRole('button',{name:'آزمایش اعلان داخل برنامه',exact:true}).click();await expect(page.getByRole('status').filter({hasText:'۲ دستگاه ثبت‌شده'})).toBeVisible();expect(key).toBeTruthy();await expect(page.getByRole('dialog').getByText('اعلان آزمایشی',{exact:true})).toBeVisible();await page.getByRole('dialog').evaluate(element=>{element.scrollTop=0});await page.screenshot({path:info.outputPath('inbox-320.png')});expect(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false)});
