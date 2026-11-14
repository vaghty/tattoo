import type { ReactNode } from 'react';
import { MarketingAccount, MarketingClosing, MarketingSession } from './session-actions';
import './marketing.css';

export { StartLink } from './session-actions';
export function MarketingFrame({ children, active }: { children: ReactNode; active?: 'pricing' | 'help' }) {
  return <MarketingSession><div className="marketing landing-page">
    <header className="mkt-header"><div className="mkt-shell mkt-header-inner">
      <a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={40} height={40} alt=""/><span>وقتی</span></a>
      <nav className="mkt-nav" aria-label="ناوبری اصلی"><a href="/landing/#features">امکانات</a><a href="/landing/#demo">نمونهٔ برنامه</a><a href="/pricing/" aria-current={active === 'pricing' ? 'page' : undefined}>اشتراک و تعرفه‌ها</a><a href="/help/" aria-current={active === 'help' ? 'page' : undefined}>راهنما</a></nav>
      <MarketingAccount/>
    </div></header>
    {children}
    <footer className="mkt-footer"><div className="mkt-shell mkt-footer-grid">
      <div><a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={36} height={36} alt=""/><span>وقتی</span></a><p>برای وقت تو و مشتری‌هایت.</p><span className="mkt-domain" dir="ltr">vaghty.com</span></div>
      <nav aria-label="دربارهٔ وقتی"><a href="/pricing/">اشتراک و تعرفه‌ها</a><a href="/help/">راهنمای شروع</a><a href="/privacy/">حریم خصوصی</a><a href="/terms/">شرایط استفاده</a></nav>
      <nav aria-label="برای مشتری‌ها"><a href="/discover/">پیدا کردن آرایشگاه</a><a href="/wallet/">نوبت‌های من</a><a href="/account/">حساب مشتری</a></nav>
      <a className="mkt-enamad" referrerPolicy="origin" target="_blank" rel="noopener" href="https://trustseal.enamad.ir/?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" aria-label="مشاهدهٔ نماد اعتماد الکترونیکی وقتی؛ در پنجرهٔ تازه"><img referrerPolicy="origin" src="https://trustseal.enamad.ir/logo.aspx?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" alt="نماد اعتماد الکترونیکی" width={96} height={104} loading="lazy" {...{code:'E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp'}}/><span>بررسی نماد اعتماد</span></a>
    </div></footer>
  </div></MarketingSession>;
}
export function MarketingClose() {
  return <section className="mkt-shell mkt-closing"><MarketingClosing/></section>;
}
