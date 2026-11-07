"use client";
import { Moon, Sun } from 'lucide-react';
import { useAppearance } from './appearance';
import { toggleAppearance } from '@/lib/browser-appearance';

export function ThemeToggle() {
  const { theme } = useAppearance();
  const dark = theme === 'dark';
  return <button type="button" className="theme-toggle" aria-label={dark ? 'استفاده از ظاهر روشن' : 'استفاده از ظاهر تیره'} onClick={toggleAppearance}><span className="theme-icon" key={theme} aria-hidden="true">{dark ? <Sun size={19}/> : <Moon size={19}/>}</span></button>;
}
