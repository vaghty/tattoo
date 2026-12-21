'use client';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Download, FileUp, Smartphone } from 'lucide-react';
import type { ClientImportResult } from '@/lib/api/contract';
import { commandKey, RequestError } from '@/lib/api/client';
import { emptyClientProfile, contactBatches, MAX_CONTACT_FILE_BYTES, parseContactFile, prepareContacts, type ContactPreview, type RawContact } from '@/lib/contact-import';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import { useLeaveGuard } from './use-leave-guard';
import './client-reports.css';

type ContactPicker = { select: (properties: string[], options: { multiple: boolean }) => Promise<RawContact[]>; getProperties?: () => Promise<string[]> };
type ImportTotals = { created: number; existing: number; duplicates: number; invalid: number };
const emptyTotals = (): ImportTotals => ({ created: 0, existing: 0, duplicates: 0, invalid: 0 });
const digits = (value: number) => value.toLocaleString('fa-IR');

function completeBatch(result: ClientImportResult, size: number) {
  if (!Array.isArray(result?.items) || result.items.length !== size) return false;
  const seen = new Set<number>();
  const totals = emptyTotals();
  for (const item of result.items) {
    if (!Number.isInteger(item?.index) || item.index < 0 || item.index >= size || seen.has(item.index)) return false;
    seen.add(item.index);
    switch (item.status) {
      case 'created': totals.created++; break;
      case 'existing': totals.existing++; break;
      case 'duplicate': totals.duplicates++; break;
      case 'invalid': totals.invalid++; break;
      default: return false;
    }
  }
  return (Object.keys(totals) as (keyof ImportTotals)[]).every(key => result[key] === totals[key]);
}

const reasons = { invalid_name: 'نام نامعتبر', invalid_phone: 'شمارهٔ نامعتبر', invalid_details: 'جزئیات نامعتبر' };

function IssueList({items, title}: {items:string[]; title:string}) {
  const [page,setPage] = useState(0);
  if (!items.length) return null;
  return <details>
    <summary>{title} ({digits(items.length)})</summary>
    <ul className="contact-import-issues">{items.slice(page*25,page*25+25).map((text,index) =>
      <li key={page*25+index}>{text}</li>)}</ul>
    {items.length>25 && <div className="action-row">
      <Button variant="outline" disabled={!page} onClick={()=>setPage(n=>n-1)}>خطاهای قبلی</Button>
      <span role="status">صفحهٔ {digits(page+1)} از {digits(Math.ceil(items.length/25))}</span>
      <Button variant="outline" disabled={(page+1)*25>=items.length} onClick={()=>setPage(n=>n+1)}>خطاهای بعدی</Button>
    </div>}
  </details>;
}

export function ContactImport({ ctx, onClose, onChanged, focusSearch }: { ctx: ProviderContext; focusSearch: () => void; onClose: () => void; onChanged: () => void }) {
  const [picker, setPicker] = useState<ContactPicker | null>(null), [preview, setPreview] = useState<ContactPreview | null>(null);
  const [error, setError] = useState<Error | null>(null), [reading, setReading] = useState(false), [busy, setBusy] = useState(false), [unknown, setUnknown] = useState(false);
  const [page, setPage] = useState(0), [excluded, setExcluded] = useState<Set<number>>(new Set()), [offset, setOffset] = useState(0), [totals, setTotals] = useState<ImportTotals>(emptyTotals);
  const [started, setStarted] = useState(false), [done, setDone] = useState(false), [serverFailures, setServerFailures] = useState<string[]>([]);
  const locked = useRef(false), pause = useRef(false), mounted = useRef(true), pendingKey = useRef(''), current = useRef(0), summary = useRef(emptyTotals());
  const [owner] = useState(()=>ctx.api.commandScope());
  const [includeDetails, setIncludeDetails] = useState(false);
  const hasDetails = useMemo(() => preview?.contacts.some(contact =>
    Object.values(contact.profile).some(Boolean)), [preview]);
  const batches = useMemo(() => {
    const chosen = preview?.contacts.filter((_, i) => !excluded.has(i)) ?? [];
    return contactBatches(includeDetails || !hasDetails ? chosen : chosen.map(({name,phone}) =>
      ({name,phone,profile:emptyClientProfile()})));
  }, [preview, excluded, includeDetails, hasDetails]);
  const localIssues = useMemo(() => preview?.issues.map(issue =>
    'ردیف ' + digits(issue.row) + ' · ' + issue.reason) ?? [], [preview]);
  const selectedCount = (preview?.contacts.length ?? 0) - excluded.size;
  useLeaveGuard(busy || unknown || (started && !done));
  useEffect(() => {
    mounted.current = true;
    const contacts = (navigator as Navigator & { contacts?: ContactPicker }).contacts;
    if (window.isSecureContext && window.top === window && contacts?.select) setPicker(contacts);
    return () => { mounted.current = false; pause.current = true; };
  }, []);

  function reset(next: ContactPreview) {
    setIncludeDetails(false); setPreview(next); setPage(0); setExcluded(new Set()); setOffset(0); setTotals(emptyTotals()); summary.current = emptyTotals(); current.current = 0; pendingKey.current = ''; setStarted(false); setDone(false); setServerFailures([]); setUnknown(false);
  }
  async function readFile(file: File) {
    if (reading || busy || started) return;
    setReading(true); setError(null);
    try {
      if (file.size > MAX_CONTACT_FILE_BYTES) throw new Error('حجم فایل باید حداکثر ۵ مگابایت باشد.');
      const next = parseContactFile(await file.text(), file.name);
      if (mounted.current) reset(next);
    } catch (cause) { if (mounted.current && cause instanceof Error) setError(cause); }
    finally { if (mounted.current) setReading(false); }
  }
  async function pickContacts() {
    if (!picker || reading || busy || started) return;
    setReading(true); setError(null);
    try {
      // select must run directly in the click gesture; no asynchronous work first.
      const contacts = await picker.select(['name', 'tel'], { multiple: true });
      if (mounted.current && contacts.length) reset(prepareContacts(contacts.map(({name,tel}) => ({name,tel}))));
    } catch (cause) { if (mounted.current && cause instanceof Error && cause.name !== 'AbortError') setError(new Error('دسترسی به مخاطب‌ها انجام نشد. دوباره انتخاب کن یا فایل مخاطب‌ها را وارد کن.')); }
    finally { if (mounted.current) setReading(false); }
  }
  function template() {
    const blob = new Blob(['\uFEFFname,phone,email,company,address,birthday,description\nمشتری نمونه,09121234567,,,,,\n'], { type: 'text/csv;charset=utf-8' });
    const url = URL.createObjectURL(blob), link = document.createElement('a'); link.href = url; link.download = 'vaghty-contacts.csv'; link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  async function run() {
    if (reading || locked.current || !batches.length || done) return;
    if (!owner || ctx.api.commandScope() !== owner) {
      setError(new Error('حساب تغییر کرده است. مخاطب‌ها را دوباره انتخاب کن.'));
      return;
    }
    locked.current = true; pause.current = false; setBusy(true); setError(null); setStarted(true);
    try {
      while (current.current < batches.length && !pause.current && mounted.current) {
        const batch = batches[current.current]; pendingKey.current ||= commandKey();
        const result = await ctx.api.call<ClientImportResult>('/v1/provider/clients/import', { method: 'POST', key: pendingKey.current, body: { contacts: batch } });
        if (!mounted.current || ctx.api.commandScope() !== owner) return;
        if (!completeBatch(result, batch.length)) {
          throw new RequestError(502, { code:'import.incomplete', request_id:'', message:'پاسخ کامل این بخش دریافت نشد.' }, null, true);
        }
        const batchNumber = current.current+1;
        pendingKey.current = ''; current.current++;
        for (const key of ['created', 'existing', 'duplicates', 'invalid'] as const) summary.current[key] += result[key];
        if (!mounted.current) break;
        setOffset(current.current); setTotals({ ...summary.current }); setUnknown(false);
        const failures = result.items.filter(item => item.status === 'invalid').map(item =>
          'بخش ' + digits(batchNumber) + '، مورد ' + digits(item.index+1) + ' · ' +
          (item.reason && Object.hasOwn(reasons, item.reason) ? reasons[item.reason] : 'نیاز به اصلاح'));
        if (failures.length) setServerFailures(old => [...old,...failures]);
      }
      if (mounted.current) { setDone(current.current === batches.length); onChanged(); }
    } catch (cause) {
      if (mounted.current) {
        setError(new Error('ورود این بخش تأیید نشد. وضعیت بخش‌ها را بررسی کن و دوباره تلاش کن.'));
        setUnknown(previous => previous || (cause instanceof Error && cause.name === 'AbortError') || (cause instanceof RequestError && (cause.outcomeUnknown || cause.code === 'command.in_flight')));
        onChanged();
      }
    } finally { locked.current = false; if (mounted.current) setBusy(false); }
  }
  function close() {
    if (busy || unknown || reading) return;
    if (!started || done || window.confirm('بخشی از مخاطب‌ها وارد شده‌اند و حفظ می‌شوند. پنجره بسته شود؟')) onClose();
  }
  return <Dialog open onOpenChange={open => { if (!open) close(); }}><DialogContent
    onCloseAutoFocus={event=>{
      if(done && owner===ctx.api.commandScope()){
        event.preventDefault();
        focusSearch();
      }
    }}
    className="workspace-dialog contact-import" allowBackdropClose={!busy && !unknown && !reading && (!preview || done)} onEscapeKeyDown={event => { if (busy || unknown || reading) event.preventDefault(); }}>
    <DialogTitle className="dialog-title">وارد کردن مخاطب‌ها</DialogTitle><DialogDescription>از گوشی فقط نام و شمارهٔ مخاطب‌های انتخابی خوانده می‌شود. تا وقتی ورود را تأیید نکنی، چیزی به سرور فرستاده نمی‌شود.</DialogDescription>
    <p className="field-note">نام و جزئیات فقط در دفتر تو ذخیره می‌شود. ثبت مخاطب حساب کاربری نمی‌سازد، پیامک نمی‌فرستد و رضایت تبلیغاتی ایجاد نمی‌کند. مشتری‌های قبلی و نام‌هایی که خودت گذاشته‌ای حفظ می‌شوند.</p>
    <div className="contact-import-sources"><Button variant="outline" onClick={() => void pickContacts()} disabled={!picker || reading || started}><Smartphone size={18}/>انتخاب از مخاطب‌های گوشی</Button><label className="contact-file"><FileUp size={18}/>انتخاب فایل CSV یا vCard<input aria-label="فایل مخاطب‌ها" type="file" accept=".csv,.vcf,text/csv,text/vcard" disabled={reading || started} onChange={event => { const file = event.target.files?.[0]; event.target.value = ''; if (file) void readFile(file); }}/></label><Button variant="ghost" disabled={reading || busy} onClick={template}><Download size={17}/>قالب نمونهٔ CSV</Button></div>
    {!picker ? <p className="field-note">انتخاب مستقیم در مرورگرهای پشتیبانی‌شده و اتصال امن فعال است. در آیفون یا مرورگرهای دیگر، مخاطب‌ها را به‌صورت vCard یا CSV خروجی بگیر و فایل را انتخاب کن.</p> : null}
    <p className="field-note">تا ۱۰٬۰۰۰ مخاطب و ۵ مگابایت در هر فایل. شمارهٔ موبایل ایران لازم است؛ هر شمارهٔ متفاوت یک مشتری است. تاریخ تولد در CSV به شکل YYYY-MM-DD میلادی است.</p>
    {reading ? <p role="status">در حال آماده‌کردن پیش‌نمایش…</p> : null}<RequestState error={error}/>
    {preview ? <><div className="contact-import-summary" role="status"><strong>{digits(preview.contacts.length)} شمارهٔ آماده</strong><span>{digits(preview.duplicates)} شمارهٔ تکراری در فایل</span><span>{digits(preview.issues.length)} ردیف نیازمند اصلاح</span></div>
      {!started && hasDetails && <label className="toggle-label">
        <input type="checkbox" checked={includeDetails} onChange={event => setIncludeDetails(event.target.checked)}/>
        جزئیات فایل مثل ایمیل، شمارهٔ دوم، نشانی، شرکت، تاریخ تولد و یادداشت هم وارد شود
      </label>}
      {!started && preview.contacts.length ? <label className="toggle-label"><input type="checkbox" checked={!excluded.size} onChange={event => setExcluded(event.target.checked ? new Set() : new Set(preview.contacts.map((_, i) => i)))}/>انتخاب همهٔ مخاطب‌های آماده</label> : null}
      {!started ? <div className="contact-import-list">{preview.contacts.slice(page * 50, (page + 1) * 50).map((contact, i) => { const index = page * 50 + i; return <label key={contact.phone}><input type="checkbox" checked={!excluded.has(index)} onChange={event => setExcluded(old => { const next = new Set(old); if (event.target.checked) next.delete(index); else next.add(index); return next; })}/><span><bdi>{contact.name}</bdi><small dir="ltr">{contact.phone}</small></span></label>; })}</div> : null}
      {!started && preview.contacts.length > 50 ? <div className="action-row"><Button variant="outline" disabled={!page} onClick={() => setPage(value => value - 1)}>قبلی</Button><span>صفحهٔ {digits(page + 1)} از {digits(Math.ceil(preview.contacts.length / 50))}</span><Button variant="outline" disabled={(page + 1) * 50 >= preview.contacts.length} onClick={() => setPage(value => value + 1)}>بعدی</Button></div> : null}
      <IssueList key={preview.total+':'+localIssues.length} items={localIssues} title="ردیف‌های واردنشده و دلیل آن‌ها"/>
      {started ? <div className="contact-import-progress" role="status">
        <progress aria-label="پیشرفت ورود مخاطب‌ها" max={batches.length} value={offset}/>
        <p>{digits(offset)} بخش از {digits(batches.length)} بررسی شد · {digits(batches.length-offset)} بخش باقی مانده</p>
        <p>{digits(totals.created)} مشتری تازه · {digits(totals.existing + totals.duplicates)} موجود یا تکراری · {digits(totals.invalid)} نامعتبر</p>
        {done ? <strong>ورود مخاطب‌ها تمام شد.</strong> : <p>{unknown
          ? 'نتیجهٔ بخش ' + digits(offset+1) + ' روشن نیست. ابتدا همان بخش بررسی می‌شود.'
          : 'ورود از بخش ' + digits(offset+1) + ' ادامه می‌یابد. بخش‌های قبلی دوباره ارسال نمی‌شوند.'}</p>}
      </div> : null}
      <IssueList items={serverFailures} title="مخاطب‌های ردشده در سرور"/>
      <div className="action-row">{done ? <Button onClick={onClose}>دیدن مشتری‌ها</Button> : <Button onClick={() => void run()} loading={busy} disabled={busy || reading || !selectedCount}>{unknown ? 'بررسی همان درخواست و ادامه' : started ? 'ادامهٔ ورود مخاطب‌ها' : 'وارد کردن ' + digits(selectedCount) + ' مخاطب'}</Button>}{busy ? <Button variant="outline" onClick={() => { pause.current = true; }}>توقف پس از بخش جاری</Button> : null}</div>
    </> : null}
  </DialogContent></Dialog>;
}
