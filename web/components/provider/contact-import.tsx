'use client';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Download, FileUp, Smartphone } from 'lucide-react';
import type { ClientImportResult } from '@/lib/api/contract';
import { commandKey, RequestError } from '@/lib/api/client';
import { contactBatches, MAX_CONTACT_FILE_BYTES, parseContactFile, prepareContacts, type ContactPreview, type RawContact } from '@/lib/contact-import';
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

export function ContactImport({ ctx, onClose, onChanged }: { ctx: ProviderContext; onClose: () => void; onChanged: () => void }) {
  const [picker, setPicker] = useState<ContactPicker | null>(null), [preview, setPreview] = useState<ContactPreview | null>(null);
  const [error, setError] = useState<Error | null>(null), [reading, setReading] = useState(false), [busy, setBusy] = useState(false), [unknown, setUnknown] = useState(false);
  const [page, setPage] = useState(0), [excluded, setExcluded] = useState<Set<number>>(new Set()), [offset, setOffset] = useState(0), [totals, setTotals] = useState<ImportTotals>(emptyTotals);
  const [started, setStarted] = useState(false), [done, setDone] = useState(false), [serverFailures, setServerFailures] = useState<string[]>([]);
  const locked = useRef(false), pause = useRef(false), mounted = useRef(true), pendingKey = useRef(''), current = useRef(0), summary = useRef(emptyTotals());
  const batches = useMemo(() => contactBatches(preview?.contacts.filter((_, i) => !excluded.has(i)) ?? []), [preview, excluded]);
  const selectedCount = (preview?.contacts.length ?? 0) - excluded.size;
  useLeaveGuard(busy || unknown || (started && !done));
  useEffect(() => {
    mounted.current = true;
    const contacts = (navigator as Navigator & { contacts?: ContactPicker }).contacts;
    if (window.isSecureContext && window.top === window && contacts?.select) setPicker(contacts);
    return () => { mounted.current = false; pause.current = true; };
  }, []);

  function reset(next: ContactPreview) {
    setPreview(next); setPage(0); setExcluded(new Set()); setOffset(0); setTotals(emptyTotals()); summary.current = emptyTotals(); current.current = 0; pendingKey.current = ''; setStarted(false); setDone(false); setServerFailures([]); setUnknown(false);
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
      const contacts = await picker.select(['name', 'tel', 'email'], { multiple: true });
      if (mounted.current && contacts.length) reset(prepareContacts(contacts));
    } catch (cause) { if (mounted.current && cause instanceof Error && cause.name !== 'AbortError') setError(new Error('دسترسی به مخاطب‌ها انجام نشد. دوباره انتخاب کن یا فایل مخاطب‌ها را وارد کن.')); }
    finally { if (mounted.current) setReading(false); }
  }
  function template() {
    const blob = new Blob(['\uFEFFname,phone,email,company,address,birthday,description\nمشتری نمونه,09121234567,,,,,\n'], { type: 'text/csv;charset=utf-8' });
    const url = URL.createObjectURL(blob), link = document.createElement('a'); link.href = url; link.download = 'vaghty-contacts.csv'; link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  async function run() {
    if (locked.current || !batches.length) return;
    locked.current = true; pause.current = false; setBusy(true); setError(null); setStarted(true);
    try {
      while (current.current < batches.length && !pause.current && mounted.current) {
        const batch = batches[current.current]; pendingKey.current ||= commandKey();
        const result = await ctx.api.call<ClientImportResult>('/v1/provider/clients/import', { method: 'POST', key: pendingKey.current, body: { contacts: batch } });
        pendingKey.current = ''; current.current++;
        for (const key of ['created', 'existing', 'duplicates', 'invalid'] as const) summary.current[key] += result[key];
        if (!mounted.current) break;
        setOffset(current.current); setTotals({ ...summary.current }); setUnknown(false);
        setServerFailures(old => [...old, ...result.items.filter(item => item.status === 'invalid').map(item => batch[item.index]?.name || 'مخاطب نامعتبر')].slice(0, 20));
      }
      if (mounted.current) { setDone(current.current === batches.length); onChanged(); }
    } catch (cause) {
      if (mounted.current) {
        if (cause instanceof Error) setError(cause);
        setUnknown((cause instanceof Error && cause.name === 'AbortError') || (cause instanceof RequestError && (cause.outcomeUnknown || cause.code === 'command.in_flight')));
        onChanged();
      }
    } finally { locked.current = false; if (mounted.current) setBusy(false); }
  }
  function close() {
    if (busy || unknown || reading) return;
    if (!started || done || window.confirm('بخشی از مخاطب‌ها وارد شده‌اند و حفظ می‌شوند. پنجره بسته شود؟')) onClose();
  }
  return <Dialog open onOpenChange={open => { if (!open) close(); }}><DialogContent className="workspace-dialog contact-import" onEscapeKeyDown={event => { if (busy || unknown || reading) event.preventDefault(); }} onPointerDownOutside={event => { if (busy || unknown || reading) event.preventDefault(); }}>
    <DialogTitle className="dialog-title">وارد کردن مخاطب‌ها</DialogTitle><DialogDescription>همهٔ مخاطب‌ها را یکجا به دفتر مشتری‌ها اضافه کن؛ داشتن حساب وقتی لازم نیست.</DialogDescription>
    <p className="field-note">نام و جزئیات فقط در دفتر تو ذخیره می‌شود. ثبت مخاطب حساب کاربری نمی‌سازد، پیامک نمی‌فرستد و رضایت تبلیغاتی ایجاد نمی‌کند. مشتری‌های قبلی و نام‌هایی که خودت گذاشته‌ای حفظ می‌شوند.</p>
    <div className="contact-import-sources"><Button variant="outline" onClick={() => void pickContacts()} disabled={!picker || reading || started}><Smartphone size={18}/>انتخاب از مخاطب‌های گوشی</Button><label className="contact-file"><FileUp size={18}/>انتخاب فایل CSV یا vCard<input aria-label="فایل مخاطب‌ها" type="file" accept=".csv,.vcf,text/csv,text/vcard" disabled={reading || started} onChange={event => { const file = event.target.files?.[0]; event.target.value = ''; if (file) void readFile(file); }}/></label><Button variant="ghost" disabled={reading || busy} onClick={template}><Download size={17}/>قالب نمونهٔ CSV</Button></div>
    {!picker ? <p className="field-note">انتخاب مستقیم در مرورگرهای پشتیبانی‌شده و اتصال امن فعال است. در آیفون یا مرورگرهای دیگر، مخاطب‌ها را به‌صورت vCard یا CSV خروجی بگیر و فایل را انتخاب کن.</p> : null}
    <p className="field-note">تا ۱۰٬۰۰۰ مخاطب و ۵ مگابایت در هر فایل. شمارهٔ موبایل ایران لازم است؛ هر شمارهٔ متفاوت یک مشتری است. تاریخ تولد در CSV به شکل YYYY-MM-DD میلادی است.</p>
    {reading ? <p role="status">در حال آماده‌کردن پیش‌نمایش…</p> : null}<RequestState error={error}/>
    {preview ? <><div className="contact-import-summary" role="status"><strong>{digits(preview.contacts.length)} شمارهٔ آماده</strong><span>{digits(preview.duplicates)} شمارهٔ تکراری در فایل</span><span>{digits(preview.issues.length)} ردیف نیازمند اصلاح</span></div>
      {!started && preview.contacts.length ? <label className="toggle-label"><input type="checkbox" checked={!excluded.size} onChange={event => setExcluded(event.target.checked ? new Set() : new Set(preview.contacts.map((_, i) => i)))}/>انتخاب همهٔ مخاطب‌های آماده</label> : null}
      {!started ? <div className="contact-import-list">{preview.contacts.slice(page * 50, (page + 1) * 50).map((contact, i) => { const index = page * 50 + i; return <label key={contact.phone}><input type="checkbox" checked={!excluded.has(index)} onChange={event => setExcluded(old => { const next = new Set(old); if (event.target.checked) next.delete(index); else next.add(index); return next; })}/><span>{contact.name}<small dir="ltr">{contact.phone}</small></span></label>; })}</div> : null}
      {!started && preview.contacts.length > 50 ? <div className="action-row"><Button variant="outline" disabled={!page} onClick={() => setPage(value => value - 1)}>قبلی</Button><span>صفحهٔ {digits(page + 1)} از {digits(Math.ceil(preview.contacts.length / 50))}</span><Button variant="outline" disabled={(page + 1) * 50 >= preview.contacts.length} onClick={() => setPage(value => value + 1)}>بعدی</Button></div> : null}
      {preview.issues.length ? <details><summary>ردیف‌های واردنشده و دلیل آن‌ها</summary><ul className="contact-import-issues">{preview.issues.slice(0, 100).map(issue => <li key={issue.row}>ردیف {digits(issue.row)} {issue.name}: {issue.reason}</li>)}</ul>{preview.issues.length > 100 ? <p>۱۰۰ مورد اول نمایش داده شده است.</p> : null}</details> : null}
      {started ? <div className="contact-import-progress" role="status"><progress aria-label="پیشرفت ورود مخاطب‌ها" max={batches.length} value={offset}/><p>{digits(totals.created)} مشتری تازه · {digits(totals.existing + totals.duplicates)} موجود یا تکراری · {digits(totals.invalid)} نامعتبر</p>{serverFailures.length ? <p>نیازمند اصلاح در فایل: {serverFailures.join('، ')}{totals.invalid > 20 ? ' (۲۰ مورد اول)' : ''}</p> : null}{done ? <strong>ورود مخاطب‌ها تمام شد.</strong> : <p>{unknown ? 'نتیجهٔ آخرین بخش روشن نیست؛ همان درخواست را بررسی کن.' : 'ورود مرحله‌ای انجام می‌شود؛ بخش‌های ثبت‌شده حفظ می‌شوند.'}</p>}</div> : null}
      <div className="action-row">{done ? <Button onClick={onClose}>دیدن مشتری‌ها</Button> : <Button onClick={() => void run()} loading={busy} disabled={busy || !selectedCount}>{unknown ? 'بررسی همان درخواست و ادامه' : started ? 'ادامهٔ ورود مخاطب‌ها' : 'وارد کردن ' + digits(selectedCount) + ' مخاطب'}</Button>}{busy ? <Button variant="outline" onClick={() => { pause.current = true; }}>توقف پس از بخش جاری</Button> : null}</div>
    </> : null}
  </DialogContent></Dialog>;
}
