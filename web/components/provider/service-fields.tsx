"use client";
import { useLayoutEffect, useRef, useState } from 'react';
import * as Slider from 'radix-ui/slider';
import { Minus, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ChoiceSelect } from '@/components/ui/time-picker';
import type { ShopService } from '@/lib/api/contract';
import { durationLabel, grouped, priceDigits, serviceError, tomanPreview } from '@/lib/setup/fields';

export function ServiceFields({ initial, editing, onSave }: { initial: ShopService; editing: boolean; onSave: (service: ShopService) => void }) {
  const [service, setService] = useState(initial), [submitted, setSubmitted] = useState(false);
  const priceInput = useRef<HTMLInputElement>(null), caretDigits = useRef<number | null>(null);
  useLayoutEffect(() => {
    if (caretDigits.current === null || !priceInput.current) return;
    const formatted = priceInput.current.value; let position = 0, count = 0;
    while (position < formatted.length && count < caretDigits.current) { if (/\d/.test(formatted[position])) count++; position++; }
    priceInput.current.setSelectionRange(position, position); caretDigits.current = null;
  }, [service.price_rial]);
  const update = (patch: Partial<ShopService>) => setService(previous => ({ ...previous, ...patch }));
  const error = serviceError(service), preview = tomanPreview(service.price_rial);
  const deposit = preview ? tomanPreview(String(((BigInt(service.price_rial) * BigInt(service.deposit_percent) + 500n) / 1000n) * 10n)) : null;
  return <form onSubmit={event => { event.preventDefault(); setSubmitted(true); if (!error) onSave({ ...service, name: service.name.trim() }); }}>
    <p className="field-note">نام، قیمت و مدت لازم‌اند. بیعانه اختیاری است و می‌تواند صفر باشد.</p>
    <label>نام خدمت <span className="requirement">ضروری</span><input required autoFocus maxLength={100} value={service.name} placeholder="مثلاً کوتاهی مو" onChange={e => update({ name: e.target.value })}/></label>
    <label htmlFor="service-price">قیمت (ریال) <span className="requirement">ضروری</span></label>
    <input ref={priceInput} id="service-price" inputMode="numeric" required dir="ltr" autoComplete="off" aria-describedby="price-preview price-help" value={grouped(service.price_rial)} placeholder="2,000,000" onChange={event => { const value = priceDigits(event.target.value); if (/^\d{0,12}$/.test(value)) { caretDigits.current = (event.target.value.slice(0, event.target.selectionStart ?? event.target.value.length).match(/[0-9۰-۹٠-٩]/g) || []).length; update({ price_rial: value.replace(/^0+(?=\d)/, '') }); } }}/>
    <div id="price-preview" className="price-preview" aria-live="polite"><small>مبلغ به تومان</small><strong>{preview?.number || 'قیمت را به ریال وارد کن'}</strong>{preview ? <span>{preview.words}</span> : null}</div>
    <p id="price-help" className="control-help">هر ۱۰ ریال = ۱ تومان · حداقل قیمت: ۲۰ هزار تومان</p>
    <fieldset className="service-duration"><legend>زمان انجام خدمت <span className="requirement">ضروری</span></legend><p className="control-help">مدتی که برای این مشتری کنار می‌گذاری.</p><div className="preset-row">{[15,30,45,60,90].map(duration => <button type="button" key={duration} aria-pressed={service.duration_minutes === duration} onClick={() => update({ duration_minutes: duration })}>{durationLabel(duration)}</button>)}</div><div className="duration-control"><button type="button" aria-label="۵ دقیقه کمتر" disabled={service.duration_minutes <= 5} onClick={() => update({ duration_minutes: service.duration_minutes - 5 })}><Minus size={18}/></button><ChoiceSelect label="مدت دقیق خدمت" value={String(service.duration_minutes)} options={Array.from({ length: 96 }, (_, i) => ({ value: String((i + 1) * 5), label: durationLabel((i + 1) * 5) }))} onChange={value => update({ duration_minutes: Number(value) })}/><button type="button" aria-label="۵ دقیقه بیشتر" disabled={service.duration_minutes >= 480} onClick={() => update({ duration_minutes: service.duration_minutes + 5 })}><Plus size={18}/></button></div></fieldset>
    <fieldset className="deposit-control"><legend>بیعانه <span className="requirement optional">اختیاری</span></legend><div className="deposit-heading"><span>{service.deposit_percent ? 'از مبلغ همین خدمت' : 'بدون بیعانه'}</span><output>{service.deposit_percent.toLocaleString('fa-IR')}٪</output></div><Slider.Root className="percent-slider" dir="ltr" min={0} max={100} step={1} value={[service.deposit_percent]} onValueChange={([value]) => update({ deposit_percent: value })}><Slider.Track className="percent-track"><Slider.Range className="percent-range"/></Slider.Track><Slider.Thumb className="percent-thumb" aria-label="درصد بیعانه" aria-valuetext={service.deposit_percent.toLocaleString('fa-IR') + ' درصد'}/></Slider.Root><div className="preset-row">{[0,25,50,100].map(percent => <button type="button" key={percent} aria-pressed={service.deposit_percent === percent} onClick={() => update({ deposit_percent: percent })}>{percent ? percent.toLocaleString('fa-IR') + '٪' : 'بدون بیعانه'}</button>)}</div><p className="control-help" aria-live="polite">{deposit ? `بیعانهٔ این خدمت: ${deposit.number}` : 'با واردکردن قیمت، مبلغ بیعانه را هم می‌بینی.'}</p></fieldset>
    {editing ? <label className="toggle-label"><input type="checkbox" checked={service.archived} onChange={e => update({ archived: e.target.checked })}/>بایگانی؛ برای نوبت تازه انتخاب نشود</label> : null}
    {submitted && error ? <p role="alert" className="field-error">{error}</p> : null}<Button type="submit">{editing ? 'ثبت تغییرات خدمت' : 'افزودن به خدمات'}</Button>
  </form>;
}
