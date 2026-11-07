"use client";
export function ThemeToggle() {
  return <button type="button" className="theme-toggle" aria-label="تغییر ظاهر روشن و تیره" onClick={() => { void import('@/lib/browser-appearance').then(module => module.toggleAppearance()); }}><span className="theme-icon" aria-hidden="true"><svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><use className="theme-show-dark" href="/theme-icons.svg#sun"/><use className="theme-show-light" href="/theme-icons.svg#moon"/></svg></span></button>;
}
