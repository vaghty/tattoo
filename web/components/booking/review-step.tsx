"use client";
import { AmountInput } from '@/components/ui/amount-input';
import { Button } from '@/components/ui/button';
import { rialToTomanInput } from '@/lib/money-input';
import { toman } from './format';
import { QuoteDetails } from './quote-details';
import type { Quote } from './types';

type Props = {
  quote: Quote;
  selectedOffer: string;
  prepayment: string;
  busy: boolean;
  onOffer: (id: string) => void;
  onPrepayment: (amount: string) => void;
  onEdit: (step: number) => void;
  onReprice: () => void;
  onContinue: () => void;
};

export function ReviewStep({ quote, selectedOffer, prepayment, busy, onOffer, onPrepayment, onEdit, onReprice, onContinue }: Props) {
  const rials = Number(prepayment) * 10;
  const changed = String(rials) !== quote.prepayment_rial;
  const valid = /^\d+$/.test(prepayment) && rials >= Number(quote.deposit_rial) && rials <= Number(quote.total_rial);
  return <>
    <QuoteDetails quote={quote}/>
    {(quote.eligible_offers?.length ?? 0) > 1 && <label className="offer-field">انتخاب پیشنهاد
      <select aria-label="انتخاب پیشنهاد" value={selectedOffer} disabled={busy} onChange={event => onOffer(event.target.value)}>
        <option value="">بهترین تخفیف به‌صورت خودکار</option>
        {quote.eligible_offers?.map(offer => <option key={offer.id} value={offer.id}>{offer.name} · {toman(offer.discount_rial)} تخفیف</option>)}
      </select>
    </label>}
    {quote.total_rial !== quote.deposit_rial || changed ? <details className="booking-payment-options">
      <summary>تغییر مبلغ پیش‌پرداخت (اختیاری)</summary>
      <AmountInput label="پیش‌پرداخت دلخواه (تومان)" value={prepayment ? String(rials) : ''}
        onChange={value => onPrepayment(rialToTomanInput(value))}
        description={'حداقل ' + toman(quote.deposit_rial) + '؛ حداکثر ' + toman(quote.total_rial)}/>
    </details> : null}
    <div className="booking-edit">
      <button className="text-action" disabled={busy} onClick={() => onEdit(0)}>تغییر خدمات</button>
      <button className="text-action" disabled={busy} onClick={() => onEdit(1)}>تغییر زمان</button>
    </div>
    <p className="booking-policy">{quote.mock_payment
      ? 'پرداخت این نسخه آزمایشی است و مبلغی برداشت نمی‌شود.'
      : 'پیش‌پرداخت بخشی از قیمت خدمات است؛ مانده در جزئیات نوبت مشخص است.'}</p>
    <div className="booking-footer">
      <div><strong>{toman(quote.due_now_rial)}</strong><small>{quote.mock_payment ? 'مبلغ پرداخت آزمایشی' : 'پرداخت اکنون'}</small></div>
      <Button disabled={busy || !valid} onClick={changed ? onReprice : onContinue}>
        {busy ? 'در حال محاسبه…' : changed ? 'به‌روزرسانی مبلغ' : 'ادامه و تأیید شماره'}
      </Button>
    </div>
  </>;
}
