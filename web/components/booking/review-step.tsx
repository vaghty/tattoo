"use client";
import { AmountInput } from '@/components/ui/amount-input';
import { Button } from '@/components/ui/button';
import { toman } from './format';
import { QuoteDetails } from './quote-details';
import { isReviewPrepaymentValid } from './prepayment';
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
  if (quote.policy_version === 'schedule-v1') return <>
    <QuoteDetails quote={quote}/>
    <div className="booking-edit-actions">
      <button className="text-action" disabled={busy} onClick={() => onEdit(0)}>تغییر خدمات</button>
      <button className="text-action" disabled={busy} onClick={() => onEdit(1)}>تغییر زمان</button>
    </div>
    <p className="booking-policy">این زمان تا تأیید نهایی رزرو نمی‌شود.</p>
    <div className="booking-footer">
      <strong>{quote.duration_minutes.toLocaleString('fa-IR')} دقیقه</strong>
      <Button disabled={busy} onClick={onContinue}>ادامه و تأیید شماره</Button>
    </div>
  </>;
  const changed = prepayment !== quote.prepayment_rial;
  const valid = isReviewPrepaymentValid(prepayment, quote);
  return <>
    <QuoteDetails quote={quote} tentative={quote.approval_required}/>
    {quote.approval_required && <p className="booking-policy">این رزرو به تأیید کسب‌وکار نیاز دارد. اکنون هزینه‌ای پرداخت نمی‌کنی و زمان رزرو نمی‌شود. مبلغ نهایی را قبل از پذیرش پیشنهاد می‌بینی.</p>}
    {!quote.approval_required && (quote.eligible_offers?.length ?? 0) > 1 && <label className="offer-field">انتخاب پیشنهاد
      <select aria-label="انتخاب پیشنهاد" value={selectedOffer} disabled={busy} onChange={event => onOffer(event.target.value)}>
        <option value="">بهترین تخفیف به‌صورت خودکار</option>
        {quote.eligible_offers?.map(offer => <option key={offer.id} value={offer.id}>{offer.name} · {toman(offer.discount_rial)} تخفیف</option>)}
      </select>
    </label>}
    {!quote.approval_required && (quote.total_rial !== quote.deposit_rial || changed) ? <details className="booking-payment-options">
      <summary>تغییر مبلغ پیش‌پرداخت (اختیاری)</summary>
      <AmountInput label="پیش‌پرداخت دلخواه (تومان)" value={prepayment}
        onChange={onPrepayment}
        description={'حداقل ' + toman(quote.deposit_rial) + '؛ حداکثر ' + toman(quote.total_rial)}/>
    </details> : null}
    <div className="booking-edit">
      <button className="text-action" disabled={busy} onClick={() => onEdit(0)}>تغییر خدمات</button>
      <button className="text-action" disabled={busy} onClick={() => onEdit(1)}>تغییر زمان</button>
    </div>
    {!quote.approval_required && <p className="booking-policy">{quote.mock_payment
      ? 'پرداخت این نسخه آزمایشی است و مبلغی برداشت نمی‌شود.'
      : 'پیش‌پرداخت بخشی از قیمت خدمات است؛ مانده در جزئیات نوبت مشخص است.'}</p>}
    <div className="booking-footer">
      <div><strong>{toman(quote.approval_required ? '0' : quote.due_now_rial)}</strong><small>{quote.approval_required ? 'هزینهٔ ارسال درخواست' : quote.mock_payment ? 'مبلغ پرداخت آزمایشی' : 'پرداخت اکنون'}</small></div>
      <Button disabled={busy || (!quote.approval_required && !valid)} onClick={changed && !quote.approval_required ? onReprice : onContinue}>
        {busy ? 'در حال محاسبه…' : changed && !quote.approval_required ? 'به‌روزرسانی مبلغ' : 'ادامه و تأیید شماره'}
      </Button>
    </div>
  </>;
}
