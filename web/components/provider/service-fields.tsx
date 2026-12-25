"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { AmountInput } from '@/components/ui/amount-input';
import { Minus, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ChoiceSelect } from '@/components/ui/time-picker';
import type { ShopService } from '@/lib/api/contract';
import { durationLabel, serviceError, tomanPreview } from '@/lib/setup/fields';

type FieldsProps={draftKey:string; initial: ShopService; editing: boolean; onSave: (service: ShopService, close?: boolean) => Promise<boolean>; busy?: boolean; onDirtyChange?: (dirty: boolean) => void};

// Keep the closed editor's shell and its controls in one lazy module. An
// explicit opener survives loading the chunk and a changed catalogue on save.
export function ServiceEditor({onClose,restoreFocus,setReady,beforeFields,children,...fields}:FieldsProps&{onClose:()=>void;restoreFocus:()=>void;setReady:(ready:boolean)=>void;beforeFields:ReactNode;children:ReactNode}){
  const panel=useRef<HTMLDivElement|null>(null);
  const claimFocus=useCallback((node:HTMLDivElement|null)=>{
    panel.current=node;
    if(!node)return;
    // Transfer focus while the loader still owns it; remove the loader only
    // after the mounted focus scope itself contains the active element.
    if(!node.contains(document.activeElement))node.focus({preventScroll:true});
    if(node.contains(document.activeElement))setReady(true);
  },[setReady]);
  return <Dialog open onOpenChange={open=>{if(!open)onClose()}}><DialogContent ref={claimFocus} className="workspace-dialog" onOpenAutoFocus={event=>{if(panel.current){event.preventDefault();claimFocus(panel.current)}}} onCloseAutoFocus={event=>{event.preventDefault();requestAnimationFrame(restoreFocus)}}>
    <DialogTitle className="dialog-title">{fields.editing?'ویرایش خدمت':'خدمت تازه'}</DialogTitle>
    <DialogDescription>قیمت و زمان را روشن کن؛ مشتری با خیال راحت انتخاب می‌کند.</DialogDescription>
    {beforeFields}<ServiceFields {...fields}/>{children}
  </DialogContent></Dialog>;
}
function ServiceFields({ draftKey, initial, editing, onSave, onDirtyChange, busy=false }: FieldsProps) {
  const [service, setService] = useState(()=>readDraft(draftKey,initial)), [submitted, setSubmitted] = useState(false);
  useEffect(()=>{onDirtyChange?.(JSON.stringify(service)!==JSON.stringify(initial))},[service,initial,onDirtyChange]);
  const formRef=useRef<HTMLFormElement>(null),lastField=useRef<HTMLElement|null>(null);
  useEffect(()=>{writeDraft(draftKey,JSON.stringify(service)===JSON.stringify(initial)?undefined:service)},[draftKey,initial,service]);
  async function persist(close=false){if(busy)return;setSubmitted(true);if(error){const form=formRef.current;const target=service.name.trim()?form?.querySelector<HTMLInputElement>('input[inputmode="decimal"]'):form?.querySelector<HTMLInputElement>('input');target?.focus();return;}if(close||JSON.stringify(service)!==JSON.stringify(initial)){const ok=await onSave({...service,name:service.name.trim()},close);if(ok)writeDraft(draftKey);else requestAnimationFrame(()=>(lastField.current||formRef.current?.querySelector<HTMLInputElement>('input'))?.focus())}}
  const update = (patch: Partial<ShopService>) => setService(previous => ({ ...previous, ...patch }));
  const error = serviceError(service), preview = tomanPreview(service.price_rial);
  return <form ref={formRef} onSubmit={event=>{event.preventDefault();void persist(true)}}><fieldset disabled={busy}>
    <p className="field-note">نام و مدت لازم‌اند. اگر قیمت مشخص نیست، آن را خالی بگذار.</p>
    <label>نام خدمت <span className="requirement">ضروری</span><input required autoFocus maxLength={100} value={service.name} placeholder="مثلاً کوتاهی مو" onChange={e => update({ name: e.target.value })}/></label>
    <AmountInput label="قیمت (تومان)" value={service.price_rial??''} onChange={price_rial=>update({price_rial})} description="اختیاری · حداقل قیمت: ۲۰ هزار تومان"/>
    <div className="price-preview" aria-live="polite">{preview?<><strong>{preview.number}</strong><span>{preview.words}</span></>:<span>قیمت با هماهنگی</span>}</div>
    <fieldset className="service-duration"><legend>زمان انجام خدمت <span className="requirement">ضروری</span></legend><p className="control-help">مدتی که برای این مشتری کنار می‌گذاری.</p><div className="preset-row">{[15,30,45,60,90].map(duration => <button type="button" key={duration} aria-pressed={service.duration_minutes === duration} onClick={() => update({ duration_minutes: duration })}>{durationLabel(duration)}</button>)}</div><div className="duration-control"><button type="button" aria-label="۵ دقیقه کمتر" disabled={service.duration_minutes <= 5} onClick={() => update({ duration_minutes: service.duration_minutes - 5 })}><Minus size={18}/></button><ChoiceSelect label="مدت دقیق خدمت" value={String(service.duration_minutes)} options={Array.from({ length: 96 }, (_, i) => ({ value: String((i + 1) * 5), label: durationLabel((i + 1) * 5) }))} onChange={value => update({ duration_minutes: Number(value) })}/><button type="button" aria-label="۵ دقیقه بیشتر" disabled={service.duration_minutes >= 480} onClick={() => update({ duration_minutes: service.duration_minutes + 5 })}><Plus size={18}/></button></div></fieldset>
    <label className="toggle-label"><input type="checkbox" checked={Boolean(service.approval_required)} onChange={e => update({ approval_required: e.target.checked || undefined })}/>رزرو نیازمند تأیید کسب‌وکار است</label>
    <p className="control-help">اگر فعال باشد، اول برای مشتری پیشنهاد می‌فرستی. فقط بعد از پذیرش او زمان رزرو می‌شود.</p>
    {editing ? <label className="toggle-label"><input type="checkbox" checked={service.archived} onChange={e => update({ archived: e.target.checked })}/>بایگانی؛ برای نوبت تازه انتخاب نشود</label> : null}
    {submitted && error ? <p role="alert" className="field-error autosave-toast autosave-error">{error}</p> : null}<Button type="submit">{'ادامه'}</Button>
  </fieldset></form>;
}
