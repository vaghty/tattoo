import type { Workspace } from './api/contract.ts';
import { intervalError, minutesOf, serviceError } from './setup/fields.ts';

export const startURL = '/login/?next=%2Fprovider%2Fsetup%2F';
export type MarketingEntry = {
  kind: 'pending' | 'error' | 'guest' | 'provider-loading' | 'new' | 'draft' | 'unpublished' | 'published' | 'customer';
  label: string;
  href: string;
  headline: readonly [string, string];
  lead: string;
  helper: string;
};

export const guestEntry: MarketingEntry = {
  kind: 'guest', label: 'ساخت صفحهٔ رایگان', href: startURL,
  headline: ['نمونه‌کارت را نشان بده.', 'نوبت‌ها را آنلاین بگیر.'],
  lead: 'یک صفحه برای سبک کارت، خدمات و وقت‌های آزادت. مشتری خودش نوبت می‌گیرد؛ قیمت‌ها و برنامهٔ کاری دست توست.',
  helper: 'ابزارهای پایه رایگان؛ شروع با شمارهٔ موبایل.',
};
export const pendingEntry: MarketingEntry = { ...guestEntry, kind: 'pending', label: 'در حال بررسی حساب…', href: '', helper: 'یک لحظه، حسابت را بررسی می‌کنیم.' };
export const errorEntry: MarketingEntry = { ...guestEntry, kind: 'error', label: 'تلاش دوباره', href: '', helper: 'وضعیت حسابت دریافت نشد. اتصال را بررسی کن و دوباره تلاش کن.' };
export const customerEntry: MarketingEntry = {
  kind: 'customer', label: 'نوبت‌های من', href: '/wallet/',
  headline: ['خوش برگشتی.', 'نوبت بعدی از اینجا.'],
  lead: 'نوبت‌هایت را دنبال کن یا برای یک رسیدگی تازه، آرایشگاه‌ها و خدماتشان را ببین.',
  helper: 'نوبت‌ها و حسابت آمادهٔ دسترسی‌اند.',
};

/** These hints mirror setup's required fields; publication is still a server command. */
export function nextSetupTask(workspace: Workspace): string | null {
  const doc = workspace.document;
  if (![doc.name, doc.owner_name, doc.address, doc.neighborhood].every(value => value.trim())) return 'نام و نشانی آرایشگاهت را کامل کن.';
  const active = doc.services.filter(service => !service.archived);
  if (!active.length || active.some(service => serviceError(service))) return 'خدمات، قیمت و مدتشان را آماده کن.';
  if (!doc.week.some(day => day.intervals.length) || [...doc.week, ...doc.exceptions].some(day => intervalError(day.intervals))) return 'ساعت کاری و استراحت‌هایت را مشخص کن.';
  if (!active.some(service => doc.week.some(day => day.intervals.some(interval => minutesOf(interval.end) - minutesOf(interval.start) >= service.duration_minutes)))) return 'برای مدت خدماتت، یک بازهٔ کاری کافی باز کن.';
  if (!workspace.username) return 'آدرس صفحه‌ات را انتخاب کن.';
  return null;
}

export function providerEntry(workspace: Workspace | null): MarketingEntry {
  if (!workspace) return { kind: 'provider-loading', label: 'رفتن به دفتر من', href: '/', headline: ['خوش برگشتی.', 'دفترت دم دست است.'], lead: 'برنامهٔ روزت، مشتری‌ها و صفحهٔ آرایشگاهت را از دفتر خودت مدیریت کن.', helper: 'در حال بررسی صفحهٔ آرایشگاهت…' };
  if (workspace.published) return { kind: 'published', label: 'رفتن به دفتر من', href: '/', headline: ['خوش برگشتی.', 'برنامهٔ کارت اینجاست.'], lead: 'نوبت‌های امروزت را ببین، برنامه‌ات را بچین و صفحهٔ خودت را با مشتری‌ها به اشتراک بگذار.', helper: 'صفحه‌ات منتشر است؛ دفترت را باز کن یا صفحهٔ عمومی را ببین.' };
  if (!workspace.id) return { kind: 'new', label: 'شروع ساخت صفحه', href: '/provider/setup/', headline: ['خوش اومدی.', 'حالا صفحهٔ خودت.'], lead: 'حسابت آماده است. آرایشگاهت را معرفی کن و خدمات و ساعت کاری را بچین تا صفحه‌ات برای رزرو آماده شود.', helper: 'از معرفی آرایشگاه شروع کن؛ هر مرحله ذخیره می‌شود.' };
  const task = nextSetupTask(workspace);
  if (task) return { kind: 'draft', label: 'ادامهٔ تکمیل صفحه', href: '/provider/setup/', headline: ['صفحه‌ات را بساز.', 'از همان‌جا که ماندی.'], lead: 'اطلاعاتی که ثبت کرده‌ای در دفترت هست. چند قدم بعدی را کامل کن تا مشتری‌ها بتوانند نوبت بگیرند.', helper: task };
  return { kind: 'unpublished', label: 'بازبینی و انتشار صفحه', href: '/provider/setup/', headline: ['صفحه‌ات آمادهٔ مرور است.', 'انتشار با انتخاب تو.'], lead: 'خدمات، ساعت کاری و نشانی صفحه‌ات را یک بار مرور کن. هر وقت آماده بودی، خودت صفحه را منتشر کن.', helper: 'صفحه‌ات هنوز منتشر نیست؛ از مرور و انتشار ادامه بده.' };
}
