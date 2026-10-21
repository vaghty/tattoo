"use client";
import { useSyncExternalStore } from 'react';
import { Moon, Sun } from 'lucide-react';

const subscribe = (update: () => void) => {
  window.addEventListener('vaghty-theme', update);
  return () => window.removeEventListener('vaghty-theme', update);
};
export function ThemeToggle() {
  const dark = useSyncExternalStore(subscribe, () => document.documentElement.dataset.theme === 'dark', () => false);
  function toggle() {
    const theme = dark ? 'light' : 'dark';
    document.documentElement.dataset.theme = theme;
    try { localStorage.setItem('vaghty-appearance', theme); } catch { /* Appearance still works without storage. */ }
    window.dispatchEvent(new Event('vaghty-theme'));
  }
  return <button type="button" className="theme-toggle" aria-label={dark ? 'استفاده از ظاهر روشن' : 'استفاده از ظاهر تیره'} onClick={toggle}>{dark ? <Sun size={19} aria-hidden="true"/> : <Moon size={19} aria-hidden="true"/>}</button>;
}
