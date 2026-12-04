"use client";
import { useRef } from 'react';
import * as Popover from 'radix-ui/popover';
import type { DatePopoverProps } from './date-picker';
import { today } from '@/lib/format';
import PersianCalendar from './persian-calendar';

export default function DatePickerPopover({ label, value, onChange, min, max, id, triggerRef, onClose }: DatePopoverProps) {
 const body = useRef<HTMLDivElement>(null), outside = useRef(false);
 const now = today();
 function save(date: string) {
  if (date >= min && date <= max) {onChange(date);onClose(true);}
 }
 return <Popover.Root open onOpenChange={next => {if(!next)onClose(!outside.current);}}>
  <Popover.Anchor virtualRef={triggerRef}/>
  <Popover.Portal><Popover.Content ref={body} id={id} className="date-popover" dir="rtl" align="start" sideOffset={8} collisionPadding={8} aria-label={label}
   onInteractOutside={event => {if(triggerRef.current?.contains(event.target as Node))event.preventDefault();else outside.current=true;}}
   onCloseAutoFocus={event => event.preventDefault()}
   onOpenAutoFocus={event => {const button=body.current?.querySelector<HTMLButtonElement>('[data-active-day]');if(button){event.preventDefault();button.focus({preventScroll:true});}}}>
   <PersianCalendar value={value} min={min} max={max} onChange={save}/>
   <div className="date-footer"><small>تقویم شمسی · به وقت تهران</small><button type="button" className="text-action" disabled={now < min || now > max} onClick={() => save(now)}>امروز</button><Popover.Close className="text-action">بستن</Popover.Close></div>
  </Popover.Content></Popover.Portal>
 </Popover.Root>;
}
