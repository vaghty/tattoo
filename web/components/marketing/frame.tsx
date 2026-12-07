import type { ReactNode } from 'react';
import { MarketingAccount, MarketingClosing, MarketingSession } from './session-actions';
import './marketing.css';

type MarketingPage = 'pricing' | 'help';

const headerLinks = [
  ['/landing/#features', 'امکانات'],
  ['/landing/#demo', 'نمونهٔ رزرو'],
  ['/pricing/', 'اشتراک و تعرفه‌ها'],
  ['/help/', 'راهنما'],
] as const;

function HeaderNav({ active, wide = false }: { active?: MarketingPage; wide?: boolean }) {
  return (
    <nav className={wide ? 'mkt-nav mkt-nav-wide' : 'mkt-nav'} aria-label="ناوبری اصلی">
      {headerLinks.map(([href, label]) => (
        <a key={href} href={href} aria-current={active && href === `/${active}/` ? 'page' : undefined}>
          {label}
        </a>
      ))}
    </nav>
  );
}

export { StartLink } from './session-actions';

export function MarketingFrame({ children, active, landing = false }: { children: ReactNode; active?: MarketingPage; landing?: boolean }) {
  return <MarketingSession><div className={landing ? "marketing landing-page mkt-frame-home" : "marketing landing-page"}>
    <header className="mkt-header">
      <div className="mkt-shell mkt-header-inner">
        <a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={40} height={40} alt=""/><span>وقتی</span></a>
        <HeaderNav active={active} wide/>
        <MarketingAccount/>
        <details className="mkt-menu">
          <summary className="mkt-menu-trigger" aria-label="فهرست ناوبری اصلی">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M4 6h16M4 12h16M4 18h16"/>
            </svg>
          </summary>
          <HeaderNav active={active}/>
        </details>
      </div>
    </header>
    {children}
    <footer className="mkt-footer"><div className="mkt-shell mkt-footer-grid">
      <div><a className="mkt-brand" href="/landing/" aria-label="وقتی، صفحهٔ اصلی"><img src="/logo.svg" width={36} height={36} alt=""/><span>وقتی</span></a><p>برای وقت تو و مشتری‌هایت.</p><bdi className="mkt-domain" dir="ltr">vaghty.com</bdi></div>
      <nav aria-label="دربارهٔ وقتی"><a href="/pricing/">اشتراک و تعرفه‌ها</a><a href="/help/">راهنمای شروع</a><a href="/privacy/">حریم خصوصی</a><a href="/terms/">شرایط استفاده</a></nav>
      <nav aria-label="برای مشتری‌ها"><a href="/discover/">پیدا کردن آرایشگاه</a><a href="/wallet/">نوبت‌های من</a><a href="/account/">حساب مشتری</a></nav>
      <a className="mkt-enamad" referrerPolicy="origin" target="_blank" rel="noopener" href="https://trustseal.enamad.ir/?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" aria-label="مشاهدهٔ نماد اعتماد الکترونیکی وقتی؛ در پنجرهٔ تازه"><img referrerPolicy="origin" src="https://trustseal.enamad.ir/logo.aspx?id=760627&Code=E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp" alt="نماد اعتماد الکترونیکی" width={96} height={104} loading="lazy" {...{code:'E8N5buagnxEcHaLNkvAZFmjtGfs4I2zp'}}/><span>بررسی نماد اعتماد</span></a>
    </div></footer>
  </div></MarketingSession>;
}
export function MarketingClose() {
  return <section className="mkt-shell mkt-closing" data-landing-section="close"><MarketingClosing/></section>;
}
