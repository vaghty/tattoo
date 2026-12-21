'use client';
import { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import type { ClientDetail as Detail, ClientHistory } from '@/lib/api/client-records';
import type { ClientContactInput } from '@/lib/api/contract';
import { emptyClientProfile } from '@/lib/contact-import';
import { dateKey, dateLabel, money, timeLabel } from '@/lib/format';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { DatePicker } from '@/components/ui/date-picker';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';
import './client-reports.css';
import { ClientOffers } from '@/components/offers/crm';
import { ClientLifecycleCard } from './client-lifecycle-card';

const statusLabels: Record<string, string> = { confirmed: 'پیش رو', in_progress: 'در حال انجام', completed: 'انجام‌شده', cancelled: 'لغوشده' };
const visitDate = (value: string | null) => value ? dateLabel(dateKey(new Date(value))) + '، ' + timeLabel(value) : 'هنوز ثبت نشده';
const activityLabels: Record<string, string> = { 'client.imported': 'ورود از مخاطب‌ها', 'client.saved': 'ثبت یا ویرایش نام و شماره', 'client.contact.saved': 'ویرایش مشخصات خصوصی', 'client.note.saved': 'ویرایش یادداشت خصوصی', 'client.archived': 'بایگانی مشتری' };

export function ClientDetail({ id, ctx, onClose, onChanged }: { id: string; ctx: ProviderContext; onClose: () => void; onChanged?: () => void }) {
  const [opener] = useState(() => typeof document !== 'undefined' && document.activeElement instanceof HTMLElement ? document.activeElement : null);
  const [detail, setDetail] = useState<Detail | null>(null), [note, setNote] = useState(''), [saved, setSaved] = useState(false);
  const [contact, setContact] = useState<ClientContactInput | null>(null), [contactSaved, setContactSaved] = useState(false);
  const [history, setHistory] = useState<ClientHistory>({ items: [], next_cursor: '' });
  const [detailError, setDetailError] = useState<Error | null>(null), [historyError, setHistoryError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true), [historyLoading, setHistoryLoading] = useState(true);
  const detailRead = useRef<AbortController | null>(null), historyRead = useRef<AbortController | null>(null);
  const noteSection = useRef<HTMLFormElement>(null), historyTitle = useRef<HTMLHeadingElement>(null);
  const noteDirty = !!detail && note !== detail.private_note;
  const noteDirtyRef = useRef(false); noteDirtyRef.current = noteDirty;
  const cmd = useCommand(ctx.api), dirty = noteDirty || (!!detail && !!contact && JSON.stringify(contact) !== JSON.stringify({ name: detail.client.name, phone: detail.client.phone, profile: detail.profile ?? emptyClientProfile() }));
  useLeaveGuard(dirty);
  const calendarGuard = cmd.unknown ? 'پیش از رفتن به تقویم، نتیجهٔ همان درخواست را بررسی کن.'
    : cmd.busy || loading ? 'پیش از رفتن به تقویم، منتظر تکمیل این کار بمان.'
    : dirty ? 'پیش از رفتن به تقویم، تغییرات پرونده را ذخیره کن یا کنار بگذار.'
    : detailError ? 'پیش از رفتن به تقویم، پرونده را دوباره بخوان.' : null;
  function jumpTo(element: HTMLElement | null) {
    element?.focus({ preventScroll: true });
    element?.scrollIntoView({ block: 'start' });
  }
  const path = '/v1/provider/clients/' + encodeURIComponent(id);
  const loadDetail = useCallback(async (preserveNote = false) => {
    detailRead.current?.abort(); const controller = new AbortController(); detailRead.current = controller; setLoading(true); setDetailError(null);
    try { const next = await ctx.api.call<Detail>(path, { fresh: true, signal: controller.signal }); if (!controller.signal.aborted) { const keep = preserveNote && noteDirtyRef.current; setDetail(old => keep && old ? { ...next, private_note: old.private_note, note_version: old.note_version } : next); if (!keep) setNote(next.private_note); } }
    catch (error) { if (!controller.signal.aborted && error instanceof Error) setDetailError(error); }
    finally { if (detailRead.current === controller) setLoading(false); }
  }, [ctx.api, path]);
  const loadHistory = useCallback(async (cursor = '') => {
    historyRead.current?.abort(); const controller = new AbortController(); historyRead.current = controller; setHistoryLoading(true); setHistoryError(null);
    try { const next = await ctx.api.call<ClientHistory>(path + '/appointments?' + new URLSearchParams({ cursor }), { fresh: true, signal: controller.signal }); if (!controller.signal.aborted) setHistory(old => ({ items: cursor ? [...old.items, ...next.items.filter(item => !old.items.some(previous => previous.id === item.id))] : next.items, next_cursor: next.next_cursor })); }
    catch (error) { if (!controller.signal.aborted && error instanceof Error) setHistoryError(error); }
    finally { if (historyRead.current === controller) setHistoryLoading(false); }
  }, [ctx.api, path]);
  useEffect(() => { void loadDetail(); void loadHistory(); return () => { detailRead.current?.abort(); historyRead.current?.abort(); }; }, [loadDetail, loadHistory]);
  function close() { if (cmd.busy || cmd.unknown) return; if (!dirty || window.confirm('تغییرات پرونده ذخیره نشده است. بدون ذخیره خارج می‌شوی؟')) onClose(); }
  async function save() { setSaved(false); if (!contact && detail && (cmd.unknown ? await cmd.retry() : await cmd.run(path + '/note', { method: 'PATCH', body: { private_note: note }, version: detail.note_version }))) { setSaved(true); await loadDetail(); } }
  async function saveContact() {
    setContactSaved(false);
    if (detail && contact && (cmd.unknown ? await cmd.retry() : await cmd.run(path + '/contact', { method: 'PATCH', body: contact, version: detail.client.version }))) { setContact(null); setContactSaved(true); await loadDetail(true); onChanged?.(); }
  }
  function beginContact() { if (detail) { cmd.clear(); setContactSaved(false); setContact({ name: detail.client.name, phone: detail.client.phone, profile: detail.profile ?? emptyClientProfile() }); } }
  return <Dialog open onOpenChange={open => { if (!open) close(); }}><DialogContent className="workspace-dialog client-detail" onCloseAutoFocus={event => { event.preventDefault(); if (opener?.isConnected) opener.focus(); }} allowBackdropClose={!cmd.busy && !cmd.unknown} onEscapeKeyDown={event => { if (cmd.busy || cmd.unknown) event.preventDefault(); }}>
    <DialogTitle className="dialog-title">{detail?.client.name || 'پروندهٔ مشتری'}</DialogTitle><DialogDescription>نام دلخواه، مشخصات و یادداشت‌ها فقط در دفتر تو هستند و حساب مشتری را تغییر نمی‌دهند.</DialogDescription>
    <RequestState error={detailError} retry={() => { if (!dirty || window.confirm('یادداشت ذخیره‌نشده با نسخهٔ تازه جایگزین شود؟')) void loadDetail(); }}/>
    {!detail && loading ? <Skeleton label="در حال خواندن پروندهٔ مشتری…"/> : null}
    {detail ? <><ClientLifecycleCard detail={detail} blockNavigation={calendarGuard} onNote={() => jumpTo(noteSection.current)} onHistory={() => jumpTo(historyTitle.current)}/>
      <div className="client-detail-identity"><a dir="ltr" href={'tel:' + detail.client.phone}>{detail.client.phone}</a>{detail.client.archived ? <span className="quiet-badge">بایگانی</span> : null}</div>
      <section className="client-contact-section" aria-labelledby="client-contact-title"><div className="client-contact-heading"><h2 id="client-contact-title">مشخصات مشتری</h2>{!contact ? <Button variant="outline" disabled={cmd.busy || cmd.unknown || loading} onClick={beginContact}>ویرایش مشخصات</Button> : null}</div>
        {contact ? <form onSubmit={event => { event.preventDefault(); void saveContact(); }}><fieldset disabled={cmd.busy || cmd.unknown || loading} className="field-grid">
          <label>نام در دفتر تو<input required maxLength={100} value={contact.name} onChange={event => setContact({ ...contact, name: event.target.value })}/></label>
          <label>شمارهٔ موبایل<input type="tel" required maxLength={32} dir="ltr" value={contact.phone} onChange={event => setContact({ ...contact, phone: event.target.value })}/></label>
          <label>ایمیل<input type="email" maxLength={254} dir="ltr" value={contact.profile.email} onChange={event => setContact({ ...contact, profile: { ...contact.profile, email: event.target.value } })}/></label>
          <label>شمارهٔ تماس دیگر<input type="tel" maxLength={40} dir="ltr" value={contact.profile.alternate_phone} onChange={event => setContact({ ...contact, profile: { ...contact.profile, alternate_phone: event.target.value } })}/></label>
          <label>شرکت یا محل کار<input maxLength={100} value={contact.profile.company} onChange={event => setContact({ ...contact, profile: { ...contact.profile, company: event.target.value } })}/></label>
          <div><DatePicker label="تاریخ تولد مشتری" value={contact.profile.birthday} max={dateKey(new Date())} min="1900-01-01" onChange={value => setContact({ ...contact, profile: { ...contact.profile, birthday: value } })}/>{contact.profile.birthday ? <Button type="button" variant="ghost" onClick={() => setContact({ ...contact, profile: { ...contact.profile, birthday: '' } })}>پاک کردن تاریخ تولد</Button> : null}</div>
          <label className="span-all">نشانی<textarea rows={2} maxLength={500} value={contact.profile.address} onChange={event => setContact({ ...contact, profile: { ...contact.profile, address: event.target.value } })}/></label>
          <label className="span-all">توضیحات مشتری<textarea rows={3} maxLength={1000} value={contact.profile.description} onChange={event => setContact({ ...contact, profile: { ...contact.profile, description: event.target.value } })}/></label>
        </fieldset><p className="field-note">نام دلخواه تو در فهرست و دفتر نوبت‌ها استفاده می‌شود. ثبت این مشخصات نیازی به حساب مشتری ندارد.</p><RequestState error={cmd.error}/><div className="action-row"><Button type="submit" disabled={cmd.busy || loading} loading={cmd.busy}>{cmd.unknown ? 'بررسی همان درخواست مشخصات' : 'ذخیرهٔ مشخصات'}</Button>{!cmd.unknown ? <Button type="button" variant="outline" disabled={cmd.busy} onClick={() => { if (!dirty || window.confirm('تغییرات مشخصات کنار گذاشته شود؟')) { setContact(null); cmd.clear(); } }}>انصراف از ویرایش</Button> : null}{cmd.error && !cmd.unknown ? <Button type="button" variant="outline" onClick={() => { if (window.confirm('تغییرات مشخصات با نسخهٔ تازه جایگزین شود؟')) { setContact(null); cmd.clear(); void loadDetail(true); } }}>خواندن مشخصات تازه</Button> : null}</div></form> : <dl className="client-detail-facts client-contact-facts">
          {detail.profile?.email ? <div><dt>ایمیل</dt><dd dir="ltr"><a href={'mailto:' + detail.profile.email}>{detail.profile.email}</a></dd></div> : null}
          {detail.profile?.alternate_phone ? <div><dt>شمارهٔ تماس دیگر</dt><dd dir="ltr"><a href={'tel:' + detail.profile.alternate_phone}>{detail.profile.alternate_phone}</a></dd></div> : null}
          {detail.profile?.company ? <div><dt>شرکت یا محل کار</dt><dd>{detail.profile.company}</dd></div> : null}
          {detail.profile?.birthday ? <div><dt>تاریخ تولد</dt><dd>{dateLabel(detail.profile.birthday)}</dd></div> : null}
          {detail.profile?.address ? <div><dt>نشانی</dt><dd>{detail.profile.address}</dd></div> : null}
          {detail.profile?.description ? <div><dt>توضیحات مشتری</dt><dd>{detail.profile.description}</dd></div> : null}
          {detail.created_at ? <div><dt>ثبت در دفتر</dt><dd>{visitDate(detail.created_at)}</dd></div> : null}
          {detail.updated_at ? <div><dt>آخرین ویرایش پرونده</dt><dd>{visitDate(detail.updated_at)}</dd></div> : null}
        </dl>}{contactSaved && !detailError ? <p role="status">مشخصات مشتری ذخیره شد.</p> : null}
      </section>
      <ClientOffers ctx={ctx} id={id} archived={detail.client.archived}/>
      <form onSubmit={event => { event.preventDefault(); void save(); }} ref={noteSection} tabIndex={-1} aria-label="بخش یادداشت خصوصی" className="client-note-form client-lifecycle-target"><label htmlFor="client-private-note">یادداشت خصوصی</label><textarea id="client-private-note" rows={4} value={note} disabled={!!contact || cmd.busy || cmd.unknown || loading} aria-describedby="client-note-help" onChange={event => { if (Array.from(event.target.value).length <= 2000) { setNote(event.target.value); setSaved(false); } }}/><p id="client-note-help" className="field-note">ترجیح مدل یا نکتهٔ لازم برای مراجعهٔ بعدی؛ تا ۲٬۰۰۰ نویسه. این یادداشت برای مشتری نمایش داده نمی‌شود.</p><p className="field-note">{Array.from(note).length.toLocaleString('fa-IR')} از ۲٬۰۰۰</p>{!contact ? <RequestState error={cmd.error}/> : null}<Button type="submit" loading={!contact && cmd.busy} disabled={!!contact || cmd.busy || loading || (!noteDirty && !cmd.unknown)}>{!contact && cmd.unknown ? 'بررسی همان درخواست ذخیره' : 'ذخیرهٔ یادداشت'}</Button>{cmd.error && !cmd.unknown && !contact ? <Button type="button" variant="outline" onClick={() => { if (!dirty || window.confirm('یادداشت ذخیره‌نشده با نسخهٔ تازه جایگزین شود؟')) { cmd.clear(); void loadDetail(); } }}>خواندن نسخهٔ تازه</Button> : null}{saved && !detailError ? <p role="status">یادداشت ذخیره شد.</p> : null}</form>
    </> : null}
    <section aria-labelledby="client-history-title"><h2 ref={historyTitle} tabIndex={-1} id="client-history-title" className="client-lifecycle-target">سوابق نوبت‌ها</h2><RequestState error={historyError} retry={() => void loadHistory(history.next_cursor && history.items.length ? history.next_cursor : '')}/>{historyLoading && !history.items.length ? <Skeleton label="در حال خواندن سوابق…"/> : null}
      <div className="client-history-list">{history.items.map(item => <article key={item.id}><div><strong>{item.service_name}</strong><span>{statusLabels[item.status] || item.status}</span></div><p>{visitDate(item.starts_at)}</p><p>قیمت خدمات: {money(item.price_rial)}{item.status === 'completed' ? <> · دریافتی ثبت‌شده: {money(item.collected_rial)}</> : null}</p>{item.payment_mode === 'mock' ? <p className="field-note">پرداخت آزمایشی؛ بدون دریافت بانکی</p> : null}<Link href={'/provider/calendar/?' + new URLSearchParams({ date: dateKey(new Date(item.starts_at)), appointment: item.id })}>جزئیات نوبت</Link></article>)}</div>
      {!historyLoading && !historyError && !history.items.length ? <p className="field-note">هنوز نوبت تأییدشده‌ای برای این مشتری ثبت نشده است.</p> : null}
      {history.next_cursor ? <Button variant="outline" disabled={historyLoading} onClick={() => void loadHistory(history.next_cursor)}>نوبت‌های بیشتر</Button> : null}
    </section>
    {detail?.activity?.length ? <section className="client-activity" aria-labelledby="client-activity-title"><h2 id="client-activity-title">تاریخچهٔ پرونده</h2><ol>{detail.activity.map((item, index) => <li key={index}><span>{activityLabels[item.kind] || 'به‌روزرسانی پرونده'}</span><time dateTime={item.created_at}>{visitDate(item.created_at)}</time></li>)}</ol>{detail.activity_truncated ? <p className="field-note">۵۰ تغییر اخیر نمایش داده شده است.</p> : null}</section> : null}
  </DialogContent></Dialog>;
}
