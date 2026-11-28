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
export const errorEntry: MarketingEntry = { ...guestEntry, kind: 'error', label: 'تلاش دوباره', href: '', helper: 'وضعیت حسابت دریافت نشد. برای بررسی دوباره تلاش کن.' };
export const customerEntry: MarketingEntry = {
  kind: 'customer', label: 'نوبت‌های من', href: '/wallet/',
  headline: ['خوش برگشتی.', 'نوبت بعدی از اینجا.'],
  lead: 'نوبت‌هایت را دنبال کن یا برای یک رسیدگی تازه، آرایشگاه‌ها و خدماتشان را ببین.',
  helper: 'نوبت‌ها و حسابت آمادهٔ دسترسی‌اند.',
};
