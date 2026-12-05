const dayMS = 86_400_000;
let dateParts: Intl.DateTimeFormat | undefined;
const asDay = (iso: string) => Date.parse(iso + 'T00:00:00Z') / dayMS;
const fromDay = (day: number) => new Date(day * dayMS).toISOString().slice(0, 10);

export const persianMonths = ['فروردین', 'اردیبهشت', 'خرداد', 'تیر', 'مرداد', 'شهریور', 'مهر', 'آبان', 'آذر', 'دی', 'بهمن', 'اسفند'];
export function isDateKey(value: string) {
 return /^\d{4}-\d{2}-\d{2}$/.test(value) && Number.isFinite(asDay(value)) && fromDay(asDay(value)) === value;
}
export function shiftDate(value: string, days: number) { return fromDay(asDay(value) + days); }
export function tehranCivilWeekday(value: string) { return (new Date(asDay(value) * dayMS).getUTCDay() + 1) % 7; }
export function persianDate(value: string) {
 const parts = (dateParts ??= new Intl.DateTimeFormat('en-US-u-ca-persian', {year:'numeric',month:'numeric',day:'numeric',timeZone:'UTC'})).formatToParts(asDay(value) * dayMS);
 const valueOf = (type: 'year' | 'month' | 'day') => Number(parts.find(p => p.type === type)?.value);
 return { year: valueOf('year'), month: valueOf('month'), day: valueOf('day') };
}
export function clipDate(value: string, min: string, max: string) { return value < min ? min : value > max ? max : value; }
export function persianMonthIndex({ year, month }: { year: number; month: number }) { return year * 12 + month - 1; }

/** Find the closest allowed day of a Persian month. ISO keys stay civil days,
 * not instants in the user's device timezone. Intl is the calendar authority. */
export function dayInPersianMonth(index: number, day: number, min: string, max: string) {
 let lo = asDay(min), hi = asDay(max);
 while (lo < hi) {
  const mid = Math.floor((lo + hi) / 2);
  const local = persianDate(fromDay(mid));
  if (persianMonthIndex(local) < index || (persianMonthIndex(local) === index && local.day < day)) lo = mid + 1;
  else hi = mid;
 }
 const result = fromDay(lo);
 return persianMonthIndex(persianDate(result)) > index && lo > asDay(min) ? fromDay(lo - 1) : result;
}
export function persianMonthCells(base: string) {
 const start = shiftDate(base, 1 - persianDate(base).day);
 const first = shiftDate(start, -tehranCivilWeekday(start));
 return Array.from({ length: 42 }, (_, day) => shiftDate(first, day));
}
