"use client";
import * as Select from 'radix-ui/select';
import { Check, ChevronDown } from 'lucide-react';
export default function ChoiceSelect({ label, value, onChange, options, disabled = false }: { label: string; value: string; onChange: (value: string) => void; options: { value: string; label: string }[]; disabled?: boolean }) {
  return <Select.Root dir="rtl" value={value} onValueChange={onChange} disabled={disabled}><Select.Trigger type="button" className="choice-trigger" aria-label={label}><Select.Value placeholder="انتخاب"/><Select.Icon><ChevronDown size={16}/></Select.Icon></Select.Trigger><Select.Portal><Select.Content className="choice-menu" position="popper" sideOffset={6} collisionPadding={12}><Select.ScrollUpButton className="choice-scroll">▲</Select.ScrollUpButton><Select.Viewport>{options.map(option => <Select.Item className="choice-item" key={option.value} value={option.value}><Select.ItemText>{option.label}</Select.ItemText><Select.ItemIndicator><Check size={16}/></Select.ItemIndicator></Select.Item>)}</Select.Viewport><Select.ScrollDownButton className="choice-scroll">▼</Select.ScrollDownButton></Select.Content></Select.Portal></Select.Root>;
}
