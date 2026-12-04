"use client";
import { useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { dateLabel, today } from '@/lib/format';
import { clipDate, dayInPersianMonth, isDateKey, persianDate, persianMonthCells, persianMonthIndex, persianMonths, shiftDate, tehranCivilWeekday } from '@/lib/persian-date';

const shortDays = ['ش', 'ی', 'د', 'س', 'چ', 'پ', 'ج'];
const fullDays = ['شنبه', 'یکشنبه', 'دوشنبه', 'سه‌شنبه', 'چهارشنبه', 'پنجشنبه', 'جمعه'];
const digit = new Intl.NumberFormat('fa-IR', { useGrouping: false });

export default function PersianCalendar({ value, onChange, min, max }: { value: string; onChange: (value: string) => void; min: string; max: string }) {
 const now = today();
 const [pointer, setPointer] = useState(() => isDateKey(value) ? value : now);
 const day = clipDate(pointer, min, max);
 const active = persianDate(day), first = persianDate(min), last = persianDate(max);
 const index = persianMonthIndex(active);
 const cells = useMemo(() => persianMonthCells(day), [day]);
 const ref = useRef<HTMLTableElement>(null), focusAfterMove = useRef(false);
 useLayoutEffect(() => {
  if (focusAfterMove.current) { focusAfterMove.current = false; ref.current?.querySelector<HTMLButtonElement>('[data-active-day]')?.focus(); }
 }, [day]);
 const startIndex = persianMonthIndex(first), endIndex = persianMonthIndex(last);
 function month(next: number, keepDay = 1) { return dayInPersianMonth(Math.max(startIndex, Math.min(endIndex, next)), keepDay, min, max); }
 function move(event: KeyboardEvent<HTMLButtonElement>, value: string) {
  let next: string;
  switch (event.key) {
   case 'ArrowLeft': next = shiftDate(value, 1); break;
   case 'ArrowRight': next = shiftDate(value, -1); break;
   case 'ArrowDown': next = shiftDate(value, 7); break;
   case 'ArrowUp': next = shiftDate(value, -7); break;
   case 'Home': next = shiftDate(value, -tehranCivilWeekday(value)); break;
   case 'End': next = shiftDate(value, 6 - tehranCivilWeekday(value)); break;
   case 'PageUp': case 'PageDown': next = month(index + (event.key === 'PageUp' ? -1 : 1) * (event.shiftKey ? 12 : 1), persianDate(value).day); break;
   default: return;
  }
  event.preventDefault();
  next = clipDate(next, min, max);
  if (next !== day) { focusAfterMove.current = true; setPointer(next); }
 }
 return <div className="vaghty-persian-calendar">
  <div className="date-calendar-nav">
   <button type="button" className="date-nav-action" disabled={index === startIndex} aria-label="ماه قبلی" onClick={() => setPointer(month(index - 1))}><ChevronRight size={20} aria-hidden="true"/></button>
   <div className="date-month-controls">
    <select aria-label="ماه تقویم" value={active.month} onChange={event => {event.stopPropagation();setPointer(month(persianMonthIndex({ year: active.year, month: Number(event.target.value) })));}
    }>{persianMonths.map((name, i) => <option key={i} value={i + 1} disabled={persianMonthIndex({ year: active.year, month: i + 1 }) < startIndex || persianMonthIndex({ year: active.year, month: i + 1 }) > endIndex}>{name}</option>)}</select>
    <select aria-label="سال تقویم" value={active.year} onChange={event => {event.stopPropagation();setPointer(month(persianMonthIndex({ year: Number(event.target.value), month: active.month })));}
    }>{Array.from({ length: last.year - first.year + 1 }, (_, i) => first.year + i).map(year => <option key={year} value={year}>{digit.format(year)}</option>)}</select>
   </div>
   <button type="button" className="date-nav-action" disabled={index === endIndex} aria-label="ماه بعدی" onClick={() => setPointer(month(index + 1))}><ChevronLeft size={20} aria-hidden="true"/></button>
  </div>
  <span className="sr-only" aria-live="polite">{persianMonths[active.month - 1]} {digit.format(active.year)}</span>
  <table ref={ref} className="date-calendar-grid" role="grid" aria-label="روزهای تقویم شمسی">
   <thead><tr>{shortDays.map((name,i) => <th key={name} scope="col" aria-label={fullDays[i]}>{name}</th>)}</tr></thead>
   <tbody>{Array.from({ length: 6 }, (_, week) => <tr key={week}>
    {cells.slice(week * 7, week * 7 + 7).map(key => {
     const local = persianDate(key), inMonth = persianMonthIndex(local) === index;
     const disabled = !inMonth || key < min || key > max;
     return <td key={key} aria-selected={value === key && !disabled}>{inMonth ? <button type="button" disabled={disabled} data-date={key}
       data-active-day={key === day ? '' : undefined} aria-label={dateLabel(key)} aria-current={key === now ? 'date' : undefined}
       tabIndex={key === day ? 0 : -1} onKeyDown={event => move(event, key)} onClick={() => onChange(key)}>{digit.format(local.day)}</button> : null}</td>;
    })}
   </tr>)}</tbody>
  </table>
 </div>;
}
