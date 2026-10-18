import type { ReactNode } from 'react';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import './marketing.css';

export const startURL = '/login/?next=%2Fprovider%2Fsetup%2F';
export function StartLink({ children = 'ساخت صفحهٔ رایگان' }: { children?: ReactNode }) {
  return <Button asChild><a href={startURL}>{children}<ArrowLeft aria-hidden="true" size={18}/></a></Button>;
}
export function MarketingFrame({ children, active }: { children: ReactNode; active?: 'pricing' | 'help' }) {
  return <div className="marketing landing-page">
    <header className="mkt-header"><div className="mkt-shell mkt-header-inner">
      <a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={40} height={40} alt=""/><span>وقتی</span></a>
      <nav className="mkt-nav" aria-label="ناوبری اصلی"><a href="/landing/#features">امکانات</a><a href="/pricing/" aria-current={active === 'pricing' ? 'page' : undefined}>رایگان و هزینه‌ها</a><a href="/help/" aria-current={active === 'help' ? 'page' : undefined}>راهنما</a></nav>
      <a className="mkt-login" href="/login/">ورود آرایشگر<ArrowLeft size={16} aria-hidden="true"/></a>
    </div></header>
    {children}
    <footer className="mkt-footer"><div className="mkt-shell mkt-footer-grid">
      <div><a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={36} height={36} alt=""/><span>وقتی</span></a><p>برای وقت تو و مشتری‌هایت.</p><span className="mkt-domain" dir="ltr">vaghty.com</span></div>
      <nav aria-label="دربارهٔ وقتی"><a href="/pricing/">رایگان و هزینه‌ها</a><a href="/help/">راهنمای شروع</a><a href="/privacy/">حریم خصوصی</a><a href="/terms/">شرایط استفاده</a></nav>
      <nav aria-label="برای مشتری‌ها"><a href="/discover/">پیدا کردن آرایشگاه</a><a href="/wallet/">نوبت‌های من</a><a href="/account/">حساب مشتری</a></nav>
      <a className="mkt-enamad" referrerPolicy="origin" target="_blank" rel="noopener" href="https://trustseal.enamad.ir/?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" aria-label="مشاهدهٔ نماد اعتماد الکترونیکی وقتی؛ در پنجرهٔ تازه"><img referrerPolicy="origin" src="https://trustseal.enamad.ir/logo.aspx?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" alt="نماد اعتماد الکترونیکی" width={96} height={104} loading="lazy" {...{code:'E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp'}}/><span>بررسی نماد اعتماد</span></a>
    </div></footer>
  </div>;
}
export function MarketingClose() {
  return <section className="mkt-shell mkt-closing"><div><p>از همین نوبت بعدی شروع کن.</p><h2>کارت حرفه‌ای است.<br/>صفحه‌ات هم باشد.</h2></div><div><StartLink/><p>ابزارهای پایه رایگان؛ شروع با شمارهٔ موبایل.</p></div></section>;
}
