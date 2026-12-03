'use client';
import { useCallback, useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import type { BusinessReport } from '@/lib/api/client-records';
import { dateLabel, money, today, timeLabel } from '@/lib/format';
import { addDays } from '@/components/calendar/model';
import { downloadReportCSV } from '@/lib/report-csv';
import { Button } from '@/components/ui/button';
import { DatePicker } from '@/components/ui/date-picker';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { ProviderGate, type ProviderContext } from './shell';
import './client-reports.css';
import './management-experience.css';

const number = (value: number) => value.toLocaleString('fa-IR');
export function ReportsScreen() { return <ProviderGate title="گزارش کسب‌وکار" active="/provider/reports/">{ctx => <Reports key={ctx.profile.id} ctx={ctx}/>}</ProviderGate>; }
function Reports({ ctx }: { ctx: ProviderContext }) {
  const [range, setRange] = useState(() => ({ from: addDays(today(), -29), to: today() }));
  const [draft, setDraft] = useState(range), [data, setData] = useState<BusinessReport | null>(null);
  const [error, setError] = useState<Error | null>(null), [loading, setLoading] = useState(true);
  const read = useRef<AbortController | null>(null);
  const load = useCallback(async () => {
    if (!ctx.workspace.id) { setLoading(false); return; }
    read.current?.abort(); const controller = new AbortController(); read.current = controller; setLoading(true); setError(null);
    try { const result = await ctx.api.call<BusinessReport>('/v1/provider/reports?' + new URLSearchParams(range), { fresh: true, signal: controller.signal }); if (!controller.signal.aborted) setData(result); }
    catch (e) { if (!controller.signal.aborted && e instanceof Error) setError(e); }
    finally { if (read.current === controller) setLoading(false); }
  }, [ctx.api, ctx.workspace.id, range]);
  useEffect(() => { setData(null); void load(); return () => read.current?.abort(); }, [load]);
  if (!ctx.workspace.id) return <div className="empty-workspace"><p>برای دیدن گزارش، اول دفترت را آماده کن.</p><Button asChild><Link href="/provider/setup/">تکمیل دفتر</Link></Button></div>;
  function preset(days: number) { const next = { from: addDays(today(), 1 - days), to: today() }; setDraft(next); setRange(next); }
  const days = Math.round((Date.parse(draft.to + 'T12:00:00Z') - Date.parse(draft.from + 'T12:00:00Z')) / 86400000) + 1;
  const selectedPreset = [7, 30, 90].find(value => range.to === today() && range.from === addDays(range.to, 1 - value));
  return <div className="business-report"><section className="provider-report-filters" aria-label="بازهٔ گزارش">
    <p className="report-intro">نوبت‌ها، مراجعه‌ها و دریافتی ثبت‌شده را برای یک بازه مرور کن.</p>
    <div className="report-presets" aria-label="بازه‌های آماده">{[7, 30, 90].map(value => <Button key={value} variant="outline" aria-pressed={selectedPreset === value} onClick={() => preset(value)}>{number(value)} روز اخیر</Button>)}</div>
    <form className="report-range" onSubmit={event => { event.preventDefault(); if (days >= 1 && days <= 366) setRange({ ...draft }); }}><DatePicker label="از تاریخ" value={draft.from} max={draft.to} onChange={from => setDraft(old => ({ ...old, from }))}/><DatePicker label="تا تاریخ" value={draft.to} min={draft.from} onChange={to => setDraft(old => ({ ...old, to }))}/><Button type="submit" disabled={!Number.isFinite(days) || days < 1 || days > 366}>نمایش گزارش</Button></form>
    {days > 366 || days < 1 ? <p role="alert">بازه باید بین ۱ تا ۳۶۶ روز باشد.</p> : null}
  </section>
    <RequestState error={error} retry={() => void load()}/>{loading && !data ? <Skeleton label="در حال آماده‌کردن گزارش…"/> : null}
    {data ? <><div className="report-explanation"><h2>{dateLabel(data.from)} تا {dateLabel(data.to)}</h2><p>مبنای بازه، تاریخ شروع نوبت به وقت تهران است. وضعیت و مبالغ، آخرین اطلاعات ثبت‌شده تا ساعت {timeLabel(data.generated_at)} هستند؛ این گزارش جریان نقدی یا سود کسب‌وکار نیست.</p>{error ? <p role="status">اطلاعات نمایش‌داده‌شده تازه نشده است.</p> : null}<div className="report-presets"><Button variant="outline" disabled={loading} onClick={() => void load()}>تازه‌سازی گزارش</Button><Button variant="outline" disabled={loading} onClick={() => downloadReportCSV(data)}>دریافت CSV روزانه</Button></div><p className="field-note">فایل CSV فقط آمار روزانه و مبالغ به ریال دارد؛ نام، شماره و یادداشت مشتری‌ها در آن نیست.</p></div>
      <dl className="report-metrics"><Metric title="نوبت‌ها بدون لغوشده‌ها" value={number(data.summary.appointments)}/><Metric title="خدمت انجام‌شده" value={number(data.summary.completed)}/><Metric title="نوبت لغوشده" value={number(data.summary.cancelled)}/><Metric title="دریافتی خدمات انجام‌شده" value={money(data.summary.recorded_receipts_rial)}/><Metric title="دریافت آنلاین" value={money(data.summary.online_receipts_rial)}/><Metric title="دریافت حضوری ثبت‌شده" value={money(data.summary.offline_receipts_rial)}/><Metric title="ماندهٔ خدمات انجام‌شده" value={money(data.summary.completed_outstanding_rial)}/><Metric title="ارزش نوبت‌های لغونشده" value={money(data.summary.scheduled_value_rial)}/></dl>
      <div className="report-columns"><section><h2>مسیر ثبت نوبت</h2><dl className="report-stat-list"><Metric title="رزرو مشتری از صفحه" value={number(data.summary.online_bookings)}/><Metric title="ثبت دستی در دفتر" value={number(data.summary.manual_bookings)}/><Metric title="دقیقهٔ نوبت‌های لغونشده" value={number(data.summary.scheduled_minutes)}/></dl><p className="field-note">رزرو آنلاین به معنی پرداخت آنلاین نیست. نوبت‌های آزمایشی، موقت و ناموفق در این شمارش نیستند.</p></section><section><h2>مشتری‌های مراجعه‌کرده</h2><dl className="report-stat-list"><Metric title="کل مشتری‌ها" value={number(data.completed_clients)}/><Metric title="اولین مراجعهٔ ثبت‌شده در این بازه" value={number(data.new_clients)}/><Metric title="دارای مراجعهٔ ثبت‌شده پیش از بازه" value={number(data.returning_clients)}/></dl><p className="field-note">فقط سابقهٔ خدمات انجام‌شده در همین دفتر مبناست؛ سابقهٔ خارج از وقتی را نمی‌دانیم.</p></section></div>
      <section><h2>خدمات انجام‌شده</h2><p className="field-note">هر خدمت انتخاب‌شده در نوبت انجام‌شده، یک بار شمرده می‌شود. نام‌ها مطابق زمان ثبت نوبت‌اند.</p>{data.services.length ? <ul className="report-services">{data.services.map(service => <li key={service.id + '\u0000' + service.name}><span>{service.name}</span><strong>{number(service.completed_selections)}</strong></li>)}</ul> : <p>هنوز خدمت انجام‌شده‌ای در این بازه ثبت نشده است.</p>}{data.services_truncated ? <p>۱۰۰ ردیف پرتکرار نمایش داده شده است.</p> : null}</section>
      <details className="report-daily"><summary>جزئیات روزانه</summary><div className="report-table" role="region" aria-label="جدول گزارش روزانه" tabIndex={0}><table><thead><tr><th scope="col">روز</th><th scope="col">نوبت</th><th scope="col">انجام‌شده</th><th scope="col">لغوشده</th><th scope="col">دریافتی ثبت‌شده</th></tr></thead><tbody>{data.days.map(day => <tr key={day.date}><th scope="row"><Link href={'/provider/calendar/?date=' + day.date}>{dateLabel(day.date)}</Link></th><td>{number(day.appointments)}</td><td>{number(day.completed)}</td><td>{number(day.cancelled)}</td><td>{money(day.recorded_receipts_rial)}</td></tr>)}</tbody></table></div></details>
      <p className="field-note">تغییر وضعیت نوبت یا ثبت دریافت تازه، گزارش همان بازه را تغییر می‌دهد. واریز به کیف پول، برداشت بانکی و ماندهٔ کیف پول جزو دریافتی خدمات این گزارش نیستند.</p>
    </> : null}
  </div>;
}
function Metric({ title, value }: { title: string; value: string }) { return <div><dt>{title}</dt><dd>{value}</dd></div>; }
