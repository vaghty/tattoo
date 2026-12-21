import { test, expect, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import { extname, resolve } from 'node:path';
import type { ClientContactInput, ClientDetail, ClientImportResult, ShopClient } from '../lib/api/contract';

const id = 'cli_00000000000000000000000001';
const profile = () => ({ email: '', alternate_phone: '', company: '', address: '', birthday: '', description: '' });
type Write = { key: string; body: unknown; version: string | undefined };
async function fixture(page: Page, options: { unknownImport?: boolean; unknownContact?: boolean; contactConflict?: boolean } = {}) {
  if (process.env.PLAYWRIGHT_EXPORT === '1') {
    await page.route('**/*', async route => {
      const path = new URL(route.request().url()).pathname;
      if (path.startsWith('/v1/')) return route.fallback();
      const file = resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out', '.' + path + (path.endsWith('/') ? 'index.html' : ''));
      if (!file.startsWith(resolve(process.env.PLAYWRIGHT_EXPORT_DIR ?? 'out') + '/')) return route.abort();
      const types: Record<string, string> = { '.html': 'text/html', '.txt': 'text/plain', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
      try { await route.fulfill({ body: await readFile(file), contentType: types[extname(file)] ?? 'application/octet-stream' }); }
      catch { await route.fulfill({ status: 404, body: '' }); }
    });
  }
  const clients: ShopClient[] = [{ id, name: 'علی رضایی', phone: '+989121234567', archived: false, version: 1 }];
  const detail: ClientDetail = { client: clients[0], profile: { ...profile(), description: 'شرح خصوصی قبلی' }, private_note: 'یادداشت قبلی', note_version: 1, last_visit: null, next_visit: null, completed_appointments: 0, recorded_receipts_rial: '0', created_at: '2026-10-01T10:00:00Z', updated_at: '2026-10-01T10:00:00Z', activity: [{ kind: 'client.imported', created_at: '2026-10-01T10:00:00Z' }], activity_truncated: false };
  const imports: Write[] = [], contacts: Write[] = [], imported = new Map<string, ClientImportResult>(), contactResults = new Map<string, unknown>();
  await page.route('**/v1/**', async route => {
    const request = route.request(), url = new URL(request.url()), path = url.pathname;
    const send = (json: unknown, status = 200) => route.fulfill({ json, status });
    // Fixture for the implemented client-offers contract.
    if(path.startsWith('/v1/provider/clients/')&&path.endsWith('/offers'))return route.fulfill({json:{items:[],history:[],notifications:[],preferences:{birthday:'',notifications:true,measurements:false},next_cursor:''}});
    if (path.endsWith('/notifications/stream')) return route.abort();
    if (path.endsWith('/profile')) return send({ id: 'provider-contacts', realm: 'provider', name: 'آراد', phone: '+989120000000', version: 1, csrf_token: 'csrf', memberships: [], test_mode: true });
    if (path.endsWith('/workspace')) return send({ id: 'biz-contacts', username: 'contacts_fixture', version: 1, published: false, document: { name: 'دفتر آزمون', services: [], week: [], exceptions: [] } });
    if (path.endsWith('/clients/import')) {
      const body = request.postDataJSON() as { contacts: ClientContactInput[] }, key = request.headers()['idempotency-key'];
      imports.push({ key, body, version: request.headers()['if-match'] });
      if (imported.has(key)) return send(imported.get(key));
      const result: ClientImportResult = { items: [], created: 0, existing: 0, duplicates: 0, invalid: 0 };
      for (const [index, contact] of body.contacts.entries()) {
        const old = clients.find(client => client.phone === contact.phone);
        const next = old ?? { id: 'cli_imported_' + clients.length, name: contact.name, phone: contact.phone, version: 1, archived: false };
        if (old) result.existing++; else { result.created++; clients.push(next); }
        result.items.push({ index, id: next.id, status: old ? 'existing' : 'created' });
      }
      imported.set(key, result);
      if (options.unknownImport && imports.length === 1) return route.abort('failed');
      return send(result);
    }
    if (path.endsWith('/clients/' + id + '/contact')) {
      const key = request.headers()['idempotency-key'], body = request.postDataJSON() as ClientContactInput;
      contacts.push({ key, body, version: request.headers()['if-match'] });
      if (contactResults.has(key)) return send(contactResults.get(key));
      if (options.contactConflict && contacts.length === 1) { detail.client.version = 2; return send({ code: 'shop.version_conflict', message: 'پرونده در صفحهٔ دیگری تغییر کرده است', request_id: 'conflict' }, 412); }
      Object.assign(detail.client, { name: body.name, phone: body.phone, version: detail.client.version + 1 }); detail.profile = body.profile;
      detail.activity.unshift({ kind: 'client.contact.saved', created_at: '2026-10-21T10:00:00Z' });
      const result = { id, version: detail.client.version }; contactResults.set(key, result);
      if (options.unknownContact && contacts.length === 1) return route.abort('failed');
      return send(result);
    }
    if (path.endsWith('/clients/' + id + '/note')) { detail.private_note = request.postDataJSON().private_note; detail.note_version++; return send({ id, note_version: detail.note_version }); }
    if (path.endsWith('/clients/' + id + '/appointments')) return send({ items: [], next_cursor: '' });
    if (path.endsWith('/clients/' + id)) return send(detail);
    if (path.endsWith('/clients')) return send({ items: clients.slice(0, 50), next_cursor: '' });
    return send({ items: [], unread_count: 0, next_cursor: '' });
  });
  return { imports, contacts, clients, detail };
}

test('complete CSV import reviews invalid/duplicate rows and recovers original batch before continuing', async ({ page }) => {
  const f = await fixture(page, { unknownImport: true });
  await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'وارد کردن مخاطب‌ها', exact: true }).click();
  const dialog = page.getByRole('dialog');
  const csv = 'name,phone,email,description\n' + Array.from({ length: 205 }, (_, i) => `مخاطب ${i},0915${String(i).padStart(7, '0')},,شرح ${i}`).join('\n') + '\nتکراری,+989150000000,,\nتلفن ثابت,02112345678,,\nنام متفاوت,+989121234567,,';
  await dialog.getByLabel('فایل مخاطب‌ها').setInputFiles({ name: 'contacts.csv', mimeType: 'text/csv', buffer: Buffer.from(csv) });
  await expect(dialog.getByText('۲۰۶ شمارهٔ آماده')).toBeVisible(); await expect(dialog.getByText('۱ شمارهٔ تکراری در فایل')).toBeVisible(); await expect(dialog.getByText('۱ ردیف نیازمند اصلاح')).toBeVisible(); expect(f.imports).toHaveLength(0);
  await dialog.getByRole('button', { name: 'وارد کردن ۲۰۶ مخاطب' }).click();
  await expect(dialog.getByRole('button', { name: 'بررسی همان درخواست و ادامه' })).toBeVisible(); await expect(dialog.getByLabel('فایل مخاطب‌ها')).toBeDisabled();
  await page.keyboard.press('Escape'); await expect(dialog).toBeVisible();
  await dialog.getByRole('button', { name: 'بررسی همان درخواست و ادامه' }).click(); await expect(dialog.getByText('ورود مخاطب‌ها تمام شد.')).toBeVisible();
  expect(f.imports).toHaveLength(4); expect(f.imports[0]).toEqual(f.imports[1]); expect(new Set(f.imports.map(write => write.key)).size).toBe(3); expect(f.clients).toHaveLength(206); expect(f.clients[0].name).toBe('علی رضایی');
  await expect(dialog.getByText(/۲۰۵ مشتری تازه · ۱ موجود یا تکراری/)).toBeVisible();
  const storage = await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } })); expect(storage).not.toContain('مخاطب 204'); expect(storage).not.toContain('0915');
  await dialog.getByRole('button', { name: 'دیدن مشتری‌ها' }).click(); await expect(dialog).toHaveCount(0);
  await expect(page.getByRole('searchbox',{name:/جست‌وجو در همهٔ مشتری‌ها/})).toBeFocused();
});

test('supported phone picker imports only chosen contacts and allows review exclusions', async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'contacts', { value: { select: async (props: string[], options: { multiple: boolean }) => { if (!options.multiple || !props.includes('name')) throw new Error('wrong picker options'); return [{ name: ['دوست اول'], tel: ['09121111222'] }, { name: ['دوست دوم'], tel: ['09123333444'] }]; } } }));
  const f = await fixture(page); await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'وارد کردن مخاطب‌ها', exact: true }).click(); const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: 'انتخاب از مخاطب‌های گوشی' }).click(); await expect(dialog.getByText('۲ شمارهٔ آماده')).toBeVisible();
  await dialog.getByRole('checkbox', { name: /دوست دوم/ }).uncheck(); await dialog.getByRole('button', { name: 'وارد کردن ۱ مخاطب' }).click(); await expect(dialog.getByText('ورود مخاطب‌ها تمام شد.')).toBeVisible();
  expect((f.imports[0].body as { contacts: ClientContactInput[] }).contacts.map(client => client.name)).toEqual(['دوست اول']);
});

test('vCard fallback preserves contact names and safe detail preview at320px', async ({ page }, info) => {
  await page.setViewportSize({ width: 320, height: 800 }); await fixture(page); await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'وارد کردن مخاطب‌ها', exact: true }).click(); const dialog = page.getByRole('dialog');
  await expect(dialog.getByRole('button', { name: 'انتخاب از مخاطب‌های گوشی' })).toBeDisabled();
  const vcf = 'BEGIN:VCARD\nVERSION:3.0\nFN:مریم دوست قدیمی\nTEL:09121111222\nEMAIL:maryam@example.test\nNOTE:توضیحات قدیمی\nEND:VCARD';
  await dialog.getByLabel('فایل مخاطب‌ها').setInputFiles({ name: 'contacts.vcf', mimeType: 'text/vcard', buffer: Buffer.from(vcf) }); await expect(dialog.getByText('مریم دوست قدیمی')).toBeVisible();
  expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBeTruthy(); await page.screenshot({ path: info.outputPath('contact-import-320.png') });
});

test('popup renames only the provider contact and preserves unsaved notes through unknown contact save', async ({ page }, info) => {
  const f = await fixture(page, { unknownContact: true }); await page.setViewportSize({ width: 390, height: 844 }); await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'پرونده علی رضایی' }).click(); const dialog = page.getByRole('dialog');
  await expect(dialog.getByText('شرح خصوصی قبلی')).toBeVisible(); await expect(dialog.getByText('ورود از مخاطب‌ها', { exact: true })).toBeVisible();
  await dialog.getByLabel('یادداشت خصوصی', { exact: true }).fill('یادداشت ذخیره‌نشده'); await dialog.getByRole('button', { name: 'ویرایش مشخصات', exact: true }).click();
  await dialog.getByLabel('نام در دفتر تو', { exact: true }).fill('علی دوست قدیمی'); await dialog.getByLabel('ایمیل', { exact: true }).fill('ali@example.test'); await dialog.getByLabel('نشانی', { exact: true }).fill('خیابان نمونه'); await dialog.getByRole('textbox', { name: 'توضیحات مشتری', exact: true }).fill('مدل کوتاه مورد علاقه');
  await dialog.getByRole('button', { name: 'ذخیرهٔ مشخصات', exact: true }).click(); await expect(dialog.getByRole('button', { name: 'بررسی همان درخواست مشخصات' })).toBeVisible(); await expect(dialog.getByLabel('نام در دفتر تو', { exact: true })).toBeDisabled();
  await page.keyboard.press('Escape'); await expect(dialog).toBeVisible(); await dialog.getByRole('button', { name: 'بررسی همان درخواست مشخصات' }).click(); await expect(dialog.getByText('مشخصات مشتری ذخیره شد.')).toBeVisible();
  expect(f.contacts).toHaveLength(2); expect(f.contacts[0]).toEqual(f.contacts[1]); expect(f.contacts[0].version).toBe('"1"');
  await expect(dialog.getByRole('heading', { name: 'علی دوست قدیمی', exact: true })).toBeVisible(); await expect(dialog.getByLabel('یادداشت خصوصی', { exact: true })).toHaveValue('یادداشت ذخیره‌نشده');
  await expect(dialog.getByRole('link', { name: 'ali@example.test' })).toHaveAttribute('href', 'mailto:ali@example.test'); await expect(dialog.getByText('ویرایش مشخصات خصوصی', { exact: true })).toBeVisible();
  await dialog.getByRole('button', { name: 'ذخیرهٔ یادداشت', exact: true }).click(); await expect(dialog.getByText('یادداشت ذخیره شد.')).toBeVisible(); expect(f.detail.private_note).toBe('یادداشت ذخیره‌نشده');
  expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBeTruthy(); await page.screenshot({ path: info.outputPath('client-contact-390.png') });
  await page.keyboard.press('Escape'); await expect(page.getByRole('heading', { name: 'علی دوست قدیمی', exact: true })).toBeVisible();
});

test('version conflict retains contact edits and fresh read requires explicit replacement', async ({ page }) => {
  const f = await fixture(page, { contactConflict: true }); await page.goto('/provider/clients/'); await page.getByRole('button', { name: 'پرونده علی رضایی' }).click(); const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: 'ویرایش مشخصات', exact: true }).click(); await dialog.getByLabel('نام در دفتر تو', { exact: true }).fill('نام دلخواه من'); await dialog.getByRole('button', { name: 'ذخیرهٔ مشخصات', exact: true }).click();
  await expect(dialog.getByText('پرونده در صفحهٔ دیگری تغییر کرده است')).toBeVisible(); await expect(dialog.getByLabel('نام در دفتر تو', { exact: true })).toHaveValue('نام دلخواه من');
  page.once('dialog', event => event.accept()); await dialog.getByRole('button', { name: 'خواندن مشخصات تازه', exact: true }).click(); await expect(dialog.getByRole('button', { name: 'ویرایش مشخصات', exact: true })).toBeVisible();
  expect(f.contacts).toHaveLength(1); expect(f.detail.client.name).toBe('علی رضایی');
});

test('incomplete second batch cannot advance or replay the first batch and all failures are reviewable', async ({page})=>{
  await fixture(page);
  const attempts:{key:string,body:string|null}[]=[];
  await page.route('**/v1/provider/clients/import',async route=>{
    const req=route.request();
    attempts.push({key:req.headers()['idempotency-key'],body:req.postData()});
    const rows=req.postDataJSON().contacts;
    if(attempts.length===1)return route.fallback();
    return route.fulfill({json:{
      created:0,existing:0,duplicates:0,invalid:rows.length,
      items:rows.map((_:unknown,index:number)=>({
        index:attempts.length===2?0:index,status:'invalid',reason:'invalid_phone'
      }))
    }});
  });
  await page.setViewportSize({width:320,height:800});
  await page.goto('/provider/clients/');
  await page.getByRole('button',{name:'وارد کردن مخاطب‌ها',exact:true}).click();
  const dialog=page.getByRole('dialog');
  const csv='name,phone\n'+Array.from({length:126},(_,i)=>'خصوصی '+i+',0915'+String(i).padStart(7,'0')).join('\n');
  await dialog.getByLabel('فایل مخاطب‌ها').setInputFiles({name:'contacts.csv',mimeType:'text/csv',buffer:Buffer.from(csv)});
  await dialog.getByRole('button',{name:'وارد کردن ۱۲۶ مخاطب'}).click();
  await expect(dialog.getByText('۱ بخش از ۲ بررسی شد · ۱ بخش باقی مانده')).toBeVisible();
  await expect(dialog.getByText(/نتیجهٔ بخش ۲/)).toBeVisible();
  expect(attempts).toHaveLength(2);
  await dialog.getByRole('button',{name:'بررسی همان درخواست و ادامه'}).click();
  await expect(dialog.getByText('ورود مخاطب‌ها تمام شد.')).toBeVisible();
  expect(attempts).toHaveLength(3);
  expect(attempts[1].key).toBeTruthy();
  expect(attempts[1]).toEqual(attempts[2]);
  expect(attempts[0].key).not.toEqual(attempts[1].key);
  await dialog.getByText(/مخاطب‌های ردشده در سرور/).click();
  await dialog.getByRole('button',{name:'خطاهای بعدی'}).click();
  await expect(dialog.getByText('بخش ۲، مورد ۲۶ · شمارهٔ نامعتبر')).toBeVisible();
  await expect(dialog).not.toContainText('خصوصی 125');
  expect(await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage]))).not.toContain('خصوصی 125');
});

test('denied picker can retry and only name and number enter a reviewed import',async({page})=>{
  await page.addInitScript(()=>{
    let count=0;
    Object.defineProperty(navigator,'contacts',{value:{select:async (props:string[])=>{
      if(props.join(',')!=='name,tel')throw new Error('unexpected fields');
      if(!count++)throw new DOMException('private example','NotAllowedError');
      return [{name:['علی‌رضا Studio ۲'],tel:['۰۹۱۲٣٤۵۶۷۸۹'],email:['private@example.test']}];
    }}});
  });
  const f=await fixture(page);
  await page.goto('/provider/clients/');
  await page.getByRole('button',{name:'وارد کردن مخاطب‌ها',exact:true}).click();
  const dialog=page.getByRole('dialog'),pick=dialog.getByRole('button',{name:'انتخاب از مخاطب‌های گوشی'});
  await pick.click();
  await expect(dialog.getByRole('alert')).toContainText('دسترسی به مخاطب‌ها انجام نشد');
  await pick.click();
  await expect(dialog.getByText('علی‌رضا Studio ۲')).toBeVisible();
  expect(f.imports).toEqual([]);
  await dialog.getByRole('button',{name:'وارد کردن ۱ مخاطب'}).click();
  await expect(dialog.getByText('ورود مخاطب‌ها تمام شد.')).toBeVisible();
  expect(JSON.stringify(f.imports)).not.toContain('private@example.test');
  expect(JSON.stringify(f.imports)).toContain('+989123456789');
});

for(const includeDetails of [false,true])test('extra contact file fields require an explicit choice '+includeDetails,async({page})=>{
 const f=await fixture(page);
 await page.goto('/provider/clients/');
 await page.getByRole('button',{name:'وارد کردن مخاطب‌ها',exact:true}).click();
 const dialog=page.getByRole('dialog');
 const file=dialog.getByLabel('فایل مخاطب‌ها');
 const csv={name:'rows.csv',mimeType:'text/csv',buffer:Buffer.from('name,phone,email,description\nآزمایشی,09121234000,private@example.test,private-note')};
 await file.setInputFiles(csv);
 const choice=dialog.getByRole('checkbox',{name:/جزئیات فایل/});
 await expect(choice).not.toBeChecked();
 await choice.check();
 await file.setInputFiles(csv);
 await expect(choice).not.toBeChecked();
 if(includeDetails)await choice.check();
 expect(f.imports).toEqual([]);
 await dialog.getByRole('button',{name:'وارد کردن ۱ مخاطب'}).click();
 await expect(dialog.getByText('ورود مخاطب‌ها تمام شد.')).toBeVisible();
 const body=JSON.stringify(f.imports[0].body);
 expect(body.includes('private@example.test')).toBe(includeDetails);
 expect(body.includes('private-note')).toBe(includeDetails);
});
