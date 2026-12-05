import Link from 'next/link';
import type { ClientDetail } from '@/lib/api/client-records';
import { dateLabel, money, timeLabel } from '@/lib/format';
import { Button } from '@/components/ui/button';
import { clientLifecycle } from './client-lifecycle';
import './client-lifecycle.css';

const lifecycleCopy = {
  scheduled: ['نوبت در برنامه', 'تقویم را روی روز نوبت باز کن یا یادداشت خصوصی را مرور کن.'],
  first: ['مراجعهٔ انجام‌شده‌ای ثبت نشده', 'برای هماهنگی مراجعه، فرم نوبت را با همین مشتری باز کن.'],
  unscheduled: ['نوبت دیگری در پرونده نیست', 'سوابق را مرور کن یا برای همین مشتری نوبت تازه هماهنگ کن.'],
  archived: ['مشتری بایگانی‌شده', 'سوابق و یادداشت‌ها در دسترس‌اند؛ از اینجا نوبت تازه ثبت نمی‌شود.'],
  unavailable: ['زمان نوبت در دسترس نیست', 'قبل از هماهنگی نوبت تازه، پرونده را دوباره بررسی کن.'],
};

function Visit({ visit }: { visit: ReturnType<typeof clientLifecycle>['next'] }) {
  if (visit.kind === 'none') return 'ثبت نشده';
  if (visit.kind === 'unavailable') return 'در دسترس نیست';
  return <time dateTime={visit.timestamp}>{dateLabel(visit.date)}، {timeLabel(visit.timestamp)}</time>;
}

export function ClientLifecycleCard({ detail, blockNavigation, onNote, onHistory }: {
  detail: ClientDetail;
  blockNavigation: string | null;
  onNote: () => void;
  onHistory: () => void;
}) {
  const lifecycle = clientLifecycle(detail);
  const [title, description] = lifecycleCopy[lifecycle.kind];
  const action = lifecycle.action;
  const receipts = typeof detail.recorded_receipts_rial === 'string' && /^\d+$/.test(detail.recorded_receipts_rial)
    ? money(detail.recorded_receipts_rial) : 'در دسترس نیست';
  const actionLabel = action?.kind === 'calendar' ? 'دیدن روز نوبت در تقویم' : 'نوبت بعدی';
  return <section className="client-lifecycle" aria-labelledby="client-lifecycle-title">
    <div className="client-lifecycle-intro">
      <h2 id="client-lifecycle-title">{title}</h2><p>{description}</p>
    </div>
    <dl className="client-lifecycle-facts">
      <div><dt>نوبت در برنامه</dt><dd><Visit visit={lifecycle.next}/></dd></div>
      <div><dt>آخرین مراجعهٔ انجام‌شده</dt><dd><Visit visit={lifecycle.last}/></dd></div>
      <div><dt>مراجعهٔ انجام‌شده</dt><dd>{lifecycle.completed?.toLocaleString('fa-IR') ?? 'در دسترس نیست'}</dd></div>
      <div><dt>دریافتی ثبت‌شدهٔ خدمات انجام‌شده</dt><dd>{receipts}</dd></div>
    </dl>
    {action ? <div className="client-lifecycle-primary">
      {blockNavigation
        ? <Button type="button" disabled aria-describedby="client-calendar-guard">{actionLabel}</Button>
        : <Button asChild><Link href={action.href} prefetch={false}>{actionLabel}</Link></Button>}
      {blockNavigation ? <p id="client-calendar-guard" role="status">{blockNavigation}</p> : null}
    </div> : null}
    <div className="client-lifecycle-shortcuts" role="group" aria-label="دسترسی سریع پرونده">
      <Button type="button" variant="outline" onClick={onNote}>رفتن به یادداشت خصوصی</Button>
      <Button type="button" variant="outline" onClick={onHistory}>رفتن به سوابق</Button>
    </div>
  </section>;
}
