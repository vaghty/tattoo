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
  kind: 'guest', label: 'ساخت صفحهٔ کسب‌وکار', href: startURL,
  headline: ['وقتت برای مشتری‌هات؛', 'نه هماهنگی نوبت‌ها.'],
  lead: 'نمونه‌کارها، خدمات و وقت‌های آزادت را در یک صفحه بگذار. مشتری خودش وقت آزاد را انتخاب می‌کند؛ برنامهٔ کاری دست توست.',
  helper: 'با شمارهٔ موبایل شروع کن. برای فعال‌سازی، اشتراک لازم است.',
};
export const pendingEntry: MarketingEntry = { ...guestEntry, kind: 'pending', label: 'در حال بررسی حساب…', href: '', helper: 'یک لحظه، حسابت را بررسی می‌کنیم.' };
export const errorEntry: MarketingEntry = { ...guestEntry, kind: 'error', label: 'تلاش دوباره', href: '', helper: 'وضعیت حسابت دریافت نشد. برای بررسی دوباره تلاش کن.' };
export const customerEntry: MarketingEntry = {
  kind: 'customer', label: 'نوبت‌های من', href: '/wallet/',
  headline: ['خوش برگشتی.', 'نوبت بعدی از اینجا.'],
  lead: 'نوبت‌هایت را دنبال کن یا برای یک رسیدگی تازه، آرایشگاه‌ها و خدماتشان را ببین.',
  helper: 'نوبت‌ها و حسابت آمادهٔ دسترسی‌اند.',
};
