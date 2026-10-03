"use client";
import { DayPicker } from 'react-day-picker/persian';
import { TZDate } from 'react-day-picker';
import 'react-day-picker/style.css';
import { today, dateKey } from '@/lib/format';
export const calendarDate = (value: string) => new TZDate(value + 'T12:00:00+03:30', 'Asia/Tehran');
export default function PersianCalendar({ value, onChange, min = '2020-01-01', max = '2100-12-31' }: { value: string; onChange: (value: string) => void; min?: string; max?: string }) {
  return <DayPicker mode="single" required autoFocus dir="rtl" timeZone="Asia/Tehran" weekStartsOn={6} numerals="arabext" selected={value ? calendarDate(value) : undefined} defaultMonth={calendarDate(value || (today() < min ? min : today() > max ? max : today()))} today={calendarDate(today())} startMonth={calendarDate(min)} endMonth={calendarDate(max)} disabled={[{ before: calendarDate(min) }, { after: calendarDate(max) }]} captionLayout="dropdown" navLayout="after" onSelect={date => { if (date) onChange(dateKey(date)); }}/ >;
}
