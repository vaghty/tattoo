import type { Appointment, CalendarDay, ShopDocument } from '../../lib/api/contract.ts';
export type CalendarView = 'day' | 'week' | 'month';
export const appointmentStatusLabels: Record<Appointment['status'], string> = {
 confirmed: 'پیش رو',
 in_progress: 'در حال انجام',
 completed: 'انجام شده',
 cancelled: 'لغو شده',
 held: 'در انتظار تأیید',
 pending: 'در انتظار پرداخت',
};
export type Selection = { date: string; start: string; end: string };
export const minute = (clock: string) => Number(clock.slice(0, 2)) * 60 + Number(clock.slice(3));
export const clock = (n: number) => `${String(Math.floor(n / 60)).padStart(2, '0')}:${String(n % 60).padStart(2, '0')}`;
export const dateObject = (date: string) => new Date(date + 'T12:00:00Z');
export function addDays(date: string, n: number) { const d = dateObject(date); d.setUTCDate(d.getUTCDate() + n); return d.toISOString().slice(0, 10); }
const persianMonth = new Intl.DateTimeFormat('en-US-u-ca-persian', { month: 'numeric', year: 'numeric', timeZone: 'UTC' });
export function monthStart(date: string) { const month = persianMonth.format(dateObject(date)); let d = date; while (persianMonth.format(dateObject(addDays(d, -1))) === month) d = addDays(d, -1); return d; }
export function nextMonth(date: string, direction: number) { const start = monthStart(date); return direction < 0 ? monthStart(addDays(start, -1)) : monthStart(addDays(start, 32)); }
export function visibleDates(date: string, view: CalendarView) {
 if (view === 'day') return [date];
 const start = view === 'month' ? monthStart(date) : date;
 const first = addDays(start, -((dateObject(start).getUTCDay() + 1) % 7));
 const count = view === 'week' ? 7 : Math.ceil((Math.round((dateObject(nextMonth(date, 1)).getTime() - dateObject(first).getTime()) / 86400000)) / 7) * 7;
 return Array.from({ length: count }, (_, i) => addDays(first, i));
}
export function canSelect(day: CalendarDay, start: number, end: number, state: 'free' | 'closed' = 'free') { return end > start && day.spans.some(s => s.state === state && minute(s.start) <= start && minute(s.end) >= end); }
// Exceptions replace a whole day. Subtract only the requested range, preserving
// all other open intervals and existing exceptions, including split shifts.
export function closeRange(doc: ShopDocument, selection: Selection): ShopDocument {
 const { date, start, end } = selection;
 if (minute(start) >= minute(end)) throw new Error('ساعت پایان باید پس از شروع باشد.');
 const intervals = doc.exceptions.find(e => e.date === date)?.intervals ?? doc.week.find(d => d.day === dateObject(date).getUTCDay())?.intervals ?? [];
 const remaining = intervals.flatMap(i => {
  if (i.end <= start || i.start >= end) return [i];
  return [...(i.start < start ? [{ start: i.start, end: start }] : []), ...(i.end > end ? [{ start: end, end: i.end }] : [])];
 });
 if (remaining.length > 4) throw new Error('این تغییر بیش از چهار بازهٔ کاری می‌سازد. ساعت کاری این روز را ویرایش کن.');
 return { ...doc, exceptions: [...doc.exceptions.filter(e => e.date !== date), { date, intervals: remaining }] };
}

export function openRange(doc: ShopDocument, selection: Selection): ShopDocument {
 const { date, start, end } = selection;
 if (minute(start) >= minute(end) || minute(end) > 1439) throw new Error('ساعت پایان باید پس از شروع و در همین روز باشد.');
 const intervals = doc.exceptions.find(e => e.date === date)?.intervals ?? doc.week.find(d => d.day === dateObject(date).getUTCDay())?.intervals ?? [];
 const merged: { start: string; end: string }[] = [];
 for (const interval of [...intervals, { start, end }].sort((a, b) => a.start.localeCompare(b.start))) {
  const last = merged[merged.length - 1];
  if (last && interval.start <= last.end) last.end = last.end > interval.end ? last.end : interval.end;
  else merged.push({ ...interval });
 }
 if (merged.length > 4) throw new Error('این تغییر بیش از چهار بازهٔ کاری می‌سازد. ساعت کاری این روز را ویرایش کن.');
 return { ...doc, exceptions: [...doc.exceptions.filter(e => e.date !== date), { date, intervals: merged }] };
}

const localTime = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Tehran', hour: '2-digit', minute: '2-digit' });
export function canMoveAppointment(day: CalendarDay, appointment: Appointment, sourceDate: string, start: number, end: number) {
 if (end <= start || start < 0 || end > 1439 || Date.parse(day.date + 'T' + clock(start) + ':00+03:30') <= Date.now()) return false;
 const intervals = day.spans.filter(s => s.state === 'free').map(s => ({ start: minute(s.start), end: minute(s.end) }));
 if (sourceDate === day.date) intervals.push({ start: minute(localTime.format(new Date(appointment.starts_at))), end: minute(localTime.format(new Date(appointment.ends_at))) });
 intervals.sort((a, b) => a.start - b.start);
 let cursor = start;
 for (const interval of intervals) { if (interval.start <= cursor && interval.end > cursor) cursor = interval.end; if (cursor >= end) return true; }
 return false;
}
