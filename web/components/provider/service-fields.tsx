"use client";
import { useEffect, useRef, useState } from 'react';
import { AmountInput } from '@/components/ui/amount-input';
import * as Slider from 'radix-ui/slider';
import { Minus, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ChoiceSelect } from '@/components/ui/time-picker';
import type { ShopService } from '@/lib/api/contract';
import { durationLabel, serviceError, tomanPreview } from '@/lib/setup/fields';

export function ServiceFields({ initial, editing, onSave, onDirtyChange, busy=false }: { initial: ShopService; editing: boolean; onSave: (service: ShopService, close?: boolean) => Promise<boolean>; busy?: boolean; onDirtyChange?: (dirty: boolean) => void }) {
  const [service, setService] = useState(initial), [submitted, setSubmitted] = useState(false);
  useEffect(()=>{onDirtyChange?.(JSON.stringify(service)!==JSON.stringify(initial))},[service,initial,onDirtyChange]);
  const formRef=useRef<HTMLFormElement>(null),lastField=useRef<HTMLElement|null>(null);
  const timer=useRef<ReturnType<typeof setTimeout>|null>(null);
  useEffect(()=>{setService(initial)},[initial]);
  useEffect(()=>()=>{if(timer.current)clearTimeout(timer.current)},[]);
  async function persist(close=false){if(timer.current)clearTimeout(timer.current);if(busy)return;setSubmitted(true);if(error){const form=formRef.current;const target=service.name.trim()?form?.querySelector<HTMLInputElement>('input[inputmode="decimal"]'):form?.querySelector<HTMLInputElement>('input');target?.focus();return;}if(close||JSON.stringify(service)!==JSON.stringify(initial)){const ok=await onSave({...service,name:service.name.trim()},close);if(!ok)requestAnimationFrame(()=>(lastField.current||formRef.current?.querySelector<HTMLInputElement>('input'))?.focus())}}
  const autoSave=useRef(()=>{});autoSave.current=()=>{if(JSON.stringify(service)!==JSON.stringify(initial))void persist()};
  const update = (patch: Partial<ShopService>) => setService(previous => ({ ...previous, ...patch }));
  const error = serviceError(service), preview = tomanPreview(service.price_rial);
  const deposit = preview ? tomanPreview(String(((BigInt(service.price_rial) * BigInt(service.deposit_percent) + 500n) / 1000n) * 10n)) : null;
  return <form ref={formRef} onBlur={event=>{lastField.current=event.target as HTMLElement;if(timer.current)clearTimeout(timer.current);timer.current=setTimeout(()=>autoSave.current(),150)}} onSubmit={event=>{event.preventDefault();void persist(true)}}><fieldset disabled={busy}>
    <p className="field-note">نام، قیمت و مدت لازم‌اند. بیعانه اختیاری است و می‌تواند صفر باشد.</p>
    <label>نام خدمت <span className="requirement">ضروری</span><input required autoFocus maxLength={100} value={service.name} placeholder="مثلاً کوتاهی مو" onChange={e => update({ name: e.target.value })}/></label>
    <AmountInput label="قیمت (تومان)" value={service.price_rial} onChange={price_rial=>update({price_rial})} required description="حداقل قیمت: ۲۰ هزار تومان"/>
    <div className="price-preview" aria-live="polite">{preview?<><strong>{preview.number}</strong><span>{preview.words}</span></>:<span>قیمت خدمت را وارد کن.</span>}</div>
    <fieldset className="service-duration"><legend>زمان انجام خدمت <span className="requirement">ضروری</span></legend><p className="control-help">مدتی که برای این مشتری کنار می‌گذاری.</p><div className="preset-row">{[15,30,45,60,90].map(duration => <button type="button" key={duration} aria-pressed={service.duration_minutes === duration} onClick={() => update({ duration_minutes: duration })}>{durationLabel(duration)}</button>)}</div><div className="duration-control"><button type="button" aria-label="۵ دقیقه کمتر" disabled={service.duration_minutes <= 5} onClick={() => update({ duration_minutes: service.duration_minutes - 5 })}><Minus size={18}/></button><ChoiceSelect label="مدت دقیق خدمت" value={String(service.duration_minutes)} options={Array.from({ length: 96 }, (_, i) => ({ value: String((i + 1) * 5), label: durationLabel((i + 1) * 5) }))} onChange={value => update({ duration_minutes: Number(value) })}/><button type="button" aria-label="۵ دقیقه بیشتر" disabled={service.duration_minutes >= 480} onClick={() => update({ duration_minutes: service.duration_minutes + 5 })}><Plus size={18}/></button></div></fieldset>
    <fieldset className="deposit-control"><legend>بیعانه <span className="requirement optional">اختیاری</span></legend><div className="deposit-heading"><span>{service.deposit_percent ? 'از مبلغ همین خدمت' : 'بدون بیعانه'}</span><output>{service.deposit_percent.toLocaleString('fa-IR')}٪</output></div><Slider.Root className="percent-slider" dir="ltr" min={0} max={100} step={1} value={[service.deposit_percent]} onValueChange={([value]) => update({ deposit_percent: value })}><Slider.Track className="percent-track"><Slider.Range className="percent-range"/></Slider.Track><Slider.Thumb className="percent-thumb" aria-label="درصد بیعانه" aria-valuetext={service.deposit_percent.toLocaleString('fa-IR') + ' درصد'}/></Slider.Root><div className="preset-row">{[0,25,50,100].map(percent => <button type="button" key={percent} aria-pressed={service.deposit_percent === percent} onClick={() => update({ deposit_percent: percent })}>{percent ? percent.toLocaleString('fa-IR') + '٪' : 'بدون بیعانه'}</button>)}</div><p className="control-help" aria-live="polite">{deposit ? `بیعانهٔ این خدمت: ${deposit.number}` : 'با واردکردن قیمت، مبلغ بیعانه را هم می‌بینی.'}</p></fieldset>
    <label className="toggle-label"><input type="checkbox" checked={Boolean(service.approval_required)} onChange={e => update({ approval_required: e.target.checked || undefined })}/>رزرو نیازمند تأیید کسب‌وکار است</label>
    <p className="control-help">اگر فعال باشد، اول برای مشتری پیشنهاد می‌فرستی. فقط بعد از پذیرش او زمان رزرو می‌شود.</p>
    {editing ? <label className="toggle-label"><input type="checkbox" checked={service.archived} onChange={e => update({ archived: e.target.checked })}/>بایگانی؛ برای نوبت تازه انتخاب نشود</label> : null}
    {submitted && error ? <p role="alert" className="field-error autosave-toast autosave-error">{error}</p> : null}<Button type="submit">{'ادامه'}</Button>
  </fieldset></form>;
}
