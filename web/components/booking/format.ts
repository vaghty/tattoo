const tehran = 'Asia/Tehran';
const price = new Intl.NumberFormat('fa-IR', { maximumFractionDigits: 1 });
const fullDate = new Intl.DateTimeFormat('fa-IR', { timeZone: tehran, weekday: 'long', day: 'numeric', month: 'long' });
const calendarDay = new Intl.DateTimeFormat('fa-IR', { timeZone: tehran, weekday: 'short', day: 'numeric', month: 'short' });

export function toman(rial: string | number) { if (rial==null||rial==='')return 'قیمت با هماهنگی';return price.format(Number(rial) / 10) + ' تومان'; }
export function persianDate(date: string) { return fullDate.format(new Date(date + 'T12:00:00+03:30')); }
export function addDays(date: string, amount: number) { const d=new Date(date+'T12:00:00Z'); d.setUTCDate(d.getUTCDate()+amount); return d.toISOString().slice(0,10); }

export function bookingWeek(today: string, selected: string) {
  const week = Math.max(0, Math.floor((Date.parse(selected) - Date.parse(today)) / (7 * 86400000)));
  return Array.from({ length: Math.min(7, Math.max(0, 61 - week * 7)) }, (_, i) => {
    const date = addDays(today, week * 7 + i);
    const parts = calendarDay.formatToParts(new Date(date + 'T12:00:00+03:30'));
    const part = (key: Intl.DateTimeFormatPartTypes) => parts.find(p => p.type === key)?.value;
    return { date, weekday: part('weekday'), number: part('day'), month: part('month') };
  });
}
