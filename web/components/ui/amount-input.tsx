"use client";
import { useEffect, useId, useRef, useState } from 'react';
import { normalizeAmount, rialToTomanInput, tomanInputToRial } from '@/lib/money-input';

export function AmountInput({ label, value, onChange, disabled, required, description }: { label: string; value: string; onChange: (rial: string) => void; disabled?: boolean; required?: boolean; description?: string }) {
  const id = useId(), emitted = useRef(value);
  const [text, setText] = useState(() => rialToTomanInput(value));
  useEffect(() => { if (value !== emitted.current) { emitted.current = value; setText(rialToTomanInput(value)); } }, [value]);
  return <label className="amount-field" htmlFor={id}>{label}<span className="amount-control"><input id={id} inputMode="decimal" dir="ltr" autoComplete="off" required={required} disabled={disabled} maxLength={18} value={text} aria-describedby={description?id+'-help':undefined} onChange={event => {
    const next = normalizeAmount(event.target.value);
    if (next && !/^\d{1,12}(\.\d?)?$/.test(next)) return;
    setText(next); emitted.current = tomanInputToRial(next); onChange(emitted.current);
  }}/><span>تومان</span></span>{description?<small id={id+'-help'}>{description}</small>:null}</label>;
}
