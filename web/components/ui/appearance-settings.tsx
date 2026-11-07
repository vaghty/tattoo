"use client";
import "./appearance-settings.css";
import { useId } from 'react';
import { Monitor, Moon, Sun } from 'lucide-react';
import { useAppearance } from './appearance';

const appearances = [['light', 'روشن', Sun], ['dark', 'تیره', Moon], ['system', 'همراه دستگاه', Monitor]] as const;
export function AppearanceSettings() {
  const { preference, setAppearance } = useAppearance();
  const id = useId();
  return <fieldset className="appearance-settings" aria-describedby={id}>
    <legend>ظاهر برنامه</legend>
    <p id={id}>انتخاب این مرورگر در همهٔ صفحه‌های وقتی حفظ می‌شود.</p>
    <div className="appearance-options">{appearances.map(([value, label, Icon]) => <label key={value} className="appearance-option" data-selected={preference === value}>
      <input className="sr-only" type="radio" name={'appearance-' + id} value={value} checked={preference === value} onChange={() => setAppearance(value)}/>
      <Icon size={19} aria-hidden="true"/><span>{label}</span>
    </label>)}</div>
  </fieldset>;
}
