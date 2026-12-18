import type { ShopInterval, ShopService } from '../api/contract.ts';

export function digits(value: string) {
  return value.replace(/[۰-۹]/g, c => String(c.charCodeAt(0) - 1776)).replace(/[٠-٩]/g, c => String(c.charCodeAt(0) - 1632));
}
export function priceDigits(value: string) { return digits(value).replace(/[,٬\s]/g, ''); }
export function grouped(value: string) { return /^\d+$/.test(value) ? BigInt(value).toLocaleString('en-US') : value; }
const ones = ['','یک','دو','سه','چهار','پنج','شش','هفت','هشت','نه','ده','یازده','دوازده','سیزده','چهارده','پانزده','شانزده','هفده','هجده','نوزده'];
const tens = ['','','بیست','سی','چهل','پنجاه','شصت','هفتاد','هشتاد','نود'];
const hundreds = ['','صد','دویست','سیصد','چهارصد','پانصد','ششصد','هفتصد','هشتصد','نهصد'];
export function persianWords(value: bigint): string {
  if (value === 0n) return 'صفر';
  const chunks: string[] = [];
  for (const unit of ['', 'هزار', 'میلیون', 'میلیارد', 'تریلیون']) {
    const n = Number(value % 1000n); value /= 1000n;
    if (!n) continue;
    const rest = n % 100;
    const words = [hundreds[Math.floor(n / 100)], rest < 20 ? ones[rest] : [tens[Math.floor(rest / 10)], ones[rest % 10]].filter(Boolean).join(' و ')].filter(Boolean).join(' و ');
    chunks.unshift(words + (unit ? ' ' + unit : ''));
  }
  return chunks.join(' و ');
}
export function tomanPreview(rial: string) {
  if (!/^\d+$/.test(rial)) return null;
  const amount = BigInt(rial), whole = amount / 10n, remainder = amount % 10n;
  return { number: grouped(String(whole)) + (remainder ? '.' + remainder : '') + ' تومان', words: persianWords(whole) + ' تومان' + (remainder ? ' و ' + persianWords(remainder) + ' ریال' : '') };
}
export function durationLabel(minutes: number) {
  return [minutes >= 60 ? Math.floor(minutes / 60).toLocaleString('fa-IR') + ' ساعت' : '', minutes % 60 ? (minutes % 60).toLocaleString('fa-IR') + ' دقیقه' : ''].filter(Boolean).join(' و ');
}
export const minutesOf = (time: string) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3));
export const clockOf = (minutes: number) => String(Math.floor(minutes / 60)).padStart(2, '0') + ':' + String(minutes % 60).padStart(2, '0');
export function intervalError(intervals: ShopInterval[]) {
  let end = -1;
  for (const interval of intervals) {
    if (![interval.start, interval.end].every(t => /^([01]\d|2[0-3]):[0-5]\d$/.test(t))) return 'ساعت شروع و پایان را انتخاب کن.';
    const start = minutesOf(interval.start), next = minutesOf(interval.end);
    if (start >= next) return 'پایان هر بازه باید بعد از شروع آن و در همان روز باشد.';
    if (start < end) return 'بازه‌ها باید به ترتیب و بدون هم‌پوشانی باشند.';
    end = next;
  }
  return intervals.length > 4 ? 'برای هر روز حداکثر چهار بازه انتخاب کن.' : '';
}
export function serviceError(service: ShopService) {
  if (!service.name.trim()) return 'نام خدمت را بنویس.';
  if (service.price_rial != null && service.price_rial !== '' && (!/^[1-9]\d*0$/.test(service.price_rial) || BigInt(service.price_rial) < 200000n || BigInt(service.price_rial) > 100000000000n)) return 'قیمت باید بین ۲۰ هزار و ۱۰ میلیارد تومان باشد.';
  if (!Number.isInteger(service.duration_minutes) || service.duration_minutes < 5 || service.duration_minutes > 480 || service.duration_minutes % 5) return 'مدت را بین ۵ دقیقه و ۸ ساعت، با گام ۵ دقیقه انتخاب کن.';
  return '';
}
