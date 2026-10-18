'use client';
import { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import type { ClientDetail as Detail, ClientHistory } from '@/lib/api/client-records';
import { dateKey, dateLabel, money, timeLabel } from '@/lib/format';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import type { ProviderContext } from './shell';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';
import './client-reports.css';

const statusLabels: Record<string, string> = { confirmed: 'پیش رو', in_progress: 'در حال انجام', completed: 'انجام‌شده', cancelled: 'لغوشده' };
const visitDate = (value: string | null) => value ? dateLabel(dateKey(new Date(value))) + '، ' + timeLabel(value) : 'هنوز ثبت نشده';

export function ClientDetail({ id, ctx, onClose }: { id: string; ctx: ProviderContext; onClose: () => void }) {
  const [opener] = useState(() => typeof document !== 'undefined' && document.activeElement instanceof HTMLElement ? document.activeElement : null);
  const [detail, setDetail] = useState<Detail | null>(null), [note, setNote] = useState(''), [saved, setSaved] = useState(false);
  const [history, setHistory] = useState<ClientHistory>({ items: [], next_cursor: '' });
  const [detailError, setDetailError] = useState<Error | null>(null), [historyError, setHistoryError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true), [historyLoading, setHistoryLoading] = useState(true);
  const detailRead = useRef<AbortController | null>(null), historyRead = useRef<AbortController | null>(null);
  const cmd = useCommand(ctx.api), dirty = !!detail && note !== detail.private_note;
  useLeaveGuard(dirty);
  const path = '/v1/provider/clients/' + encodeURIComponent(id);
  const loadDetail = useCallback(async () => {
    detailRead.current?.abort(); const controller = new AbortController(); detailRead.current = controller; setLoading(true); setDetailError(null);
    try { const next = await ctx.api.call<Detail>(path, { fresh: true, signal: controller.signal }); if (!controller.signal.aborted) { setDetail(next); setNote(next.private_note); } }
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
  function close() { if (cmd.busy || cmd.unknown) return; if (!dirty || window.confirm('یادداشت ذخیره نشده است. بدون ذخیره خارج می‌شوی؟')) onClose(); }
  async function save() { setSaved(false); if (detail && await cmd.run(path + '/note', { method: 'PATCH', body: { private_note: note }, version: detail.note_version })) { setSaved(true); await loadDetail(); } }
  return <Dialog open onOpenChange={open => { if (!open) close(); }}><DialogContent className="workspace-dialog client-detail" onCloseAutoFocus={event => { event.preventDefault(); if (opener?.isConnected) opener.focus(); }} onEscapeKeyDown={event => { if (cmd.busy || cmd.unknown) event.preventDefault(); }} onPointerDownOutside={event => { if (cmd.busy || cmd.unknown) event.preventDefault(); }}>
    <DialogTitle className="dialog-title">{detail?.client.name || 'پروندهٔ مشتری'}</DialogTitle><DialogDescription>سوابق نوبت و یادداشت خصوصی، فقط در دفتر خودت.</DialogDescription>
    <RequestState error={detailError} retry={() => { if (!dirty || window.confirm('یادداشت ذخیره‌نشده با نسخهٔ تازه جایگزین شود؟')) void loadDetail(); }}/>
    {!detail && loading ? <Skeleton label="در حال خواندن پروندهٔ مشتری…"/> : null}
    {detail ? <><div className="client-detail-identity"><a dir="ltr" href={'tel:' + detail.client.phone}>{detail.client.phone}</a>{detail.client.archived ? <span className="quiet-badge">بایگانی</span> : <Button asChild><Link href={'/provider/calendar/?book=1&client=' + encodeURIComponent(id)}>نوبت بعدی</Link></Button>}</div>
      <dl className="client-detail-facts"><div><dt>آخرین مراجعهٔ انجام‌شده</dt><dd>{visitDate(detail.last_visit)}</dd></div><div><dt>نوبت بعدی</dt><dd>{visitDate(detail.next_visit)}</dd></div><div><dt>مراجعهٔ انجام‌شده</dt><dd>{detail.completed_appointments.toLocaleString('fa-IR')}</dd></div><div><dt>دریافتی ثبت‌شدهٔ خدمات انجام‌شده</dt><dd>{money(detail.recorded_receipts_rial)}</dd></div></dl>
      <form onSubmit={event => { event.preventDefault(); void save(); }} className="client-note-form"><label htmlFor="client-private-note">یادداشت خصوصی</label><textarea id="client-private-note" rows={4} value={note} disabled={cmd.busy || cmd.unknown || loading} aria-describedby="client-note-help" onChange={event => { if (Array.from(event.target.value).length <= 2000) { setNote(event.target.value); setSaved(false); } }}/><p id="client-note-help" className="field-note">ترجیح مدل یا نکتهٔ لازم برای مراجعهٔ بعدی؛ تا ۲٬۰۰۰ نویسه. این یادداشت برای مشتری نمایش داده نمی‌شود.</p><p className="field-note">{Array.from(note).length.toLocaleString('fa-IR')} از ۲٬۰۰۰</p><RequestState error={cmd.error}/><Button type="submit" loading={cmd.busy} disabled={cmd.busy || loading || (!dirty && !cmd.unknown)}>{cmd.unknown ? 'بررسی همان درخواست ذخیره' : 'ذخیرهٔ یادداشت'}</Button>{cmd.error && !cmd.unknown ? <Button type="button" variant="outline" onClick={() => { if (!dirty || window.confirm('یادداشت ذخیره‌نشده با نسخهٔ تازه جایگزین شود؟')) { cmd.clear(); void loadDetail(); } }}>خواندن نسخهٔ تازه</Button> : null}{saved && !detailError ? <p role="status">یادداشت ذخیره شد.</p> : null}</form>
    </> : null}
    <section aria-labelledby="client-history-title"><h2 id="client-history-title">سوابق نوبت‌ها</h2><RequestState error={historyError} retry={() => void loadHistory(history.next_cursor && history.items.length ? history.next_cursor : '')}/>{historyLoading && !history.items.length ? <Skeleton label="در حال خواندن سوابق…"/> : null}
      <div className="client-history-list">{history.items.map(item => <article key={item.id}><div><strong>{item.service_name}</strong><span>{statusLabels[item.status] || item.status}</span></div><p>{visitDate(item.starts_at)}</p><p>قیمت خدمات: {money(item.price_rial)}{item.status === 'completed' ? <> · دریافتی ثبت‌شده: {money(item.collected_rial)}</> : null}</p>{item.payment_mode === 'mock' ? <p className="field-note">پرداخت آزمایشی؛ بدون دریافت بانکی</p> : null}<Link href={'/provider/calendar/?' + new URLSearchParams({ date: dateKey(new Date(item.starts_at)), appointment: item.id })}>جزئیات نوبت</Link></article>)}</div>
      {!historyLoading && !historyError && !history.items.length ? <p className="field-note">هنوز نوبت تأییدشده‌ای برای این مشتری ثبت نشده است.</p> : null}
      {history.next_cursor ? <Button variant="outline" disabled={historyLoading} onClick={() => void loadHistory(history.next_cursor)}>نوبت‌های بیشتر</Button> : null}
    </section>
  </DialogContent></Dialog>;
}
