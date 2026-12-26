"use client";

import { useEffect, useState } from 'react';
import { BadgeCheck } from 'lucide-react';
import type { ProviderSubscription } from '@/lib/api/contract';
import { subscriptionInstant } from '@/lib/subscription-instant';
import { money } from '@/lib/money-format';
import { Button } from '@/components/ui/button';
import { PlanComparison } from './plan-comparison';
import './receipt.css';

type ReceiptAPI = { call: <T>(path: string, options: { fresh: boolean; signal: AbortSignal }) => Promise<T> };
type Receipt = { until: string };

export function ProPurchaseReceipt({ api, orderID, paymentID, amountRial }: {
  api: ReceiptAPI; orderID: string; paymentID: string; amountRial: string;
}) {
  const [receipt, setReceipt] = useState<Receipt | null>(null);
  const [revision, setRevision] = useState(0);
  const [checking, setChecking] = useState(true);
  useEffect(() => {
    const controller = new AbortController();
    setReceipt(null);
    setChecking(true);
    void api.call<ProviderSubscription>('/v1/provider/subscription', { fresh: true, signal: controller.signal }).then(snapshot => {
      if (controller.signal.aborted || !snapshot || !Array.isArray(snapshot.orders)) return;
      const matched = snapshot.orders.some(item => item && item.id === orderID && item.plan === 'pro'
        && item.state === 'paid' && item.payment_id === paymentID && item.price_rial === amountRial);
      if (!matched || !snapshot.business_id || snapshot.status !== 'active'
        || snapshot.effective !== true || snapshot.plan !== 'pro') return;
      const now = Date.parse(snapshot.server_now);
      const until = snapshot.pro_until;
      if (until && Date.parse(until) > now && snapshot.effective_until && Date.parse(snapshot.effective_until) > now) {
        setReceipt({ until: Date.parse(until) <= Date.parse(snapshot.effective_until) ? until : snapshot.effective_until });
      }
    }).catch(() => {
      // Keep the paid receipt visible when entitlement verification is unavailable.
    }).finally(() => {
      if (!controller.signal.aborted) setChecking(false);
    });
    return () => controller.abort();
  }, [api, orderID, paymentID, amountRial, revision]);

  return <section className={'money-card money-payment pro-receipt-card' + (receipt ? ' pro-receipt' : '')} aria-labelledby="pro-receipt-title">
    <div className="pro-receipt-heading" role="status">
      <span><BadgeCheck size={26} aria-hidden="true"/></span>
      <div>
        <h2 id="pro-receipt-title">{receipt?.until ? 'اشتراک پرو فعاله' : 'پرداخت اشتراک تأیید شد'}</h2>
        {receipt?.until ? <p>اعتبار دسترسی تا <time dateTime={receipt.until}>{subscriptionInstant(receipt.until)}</time></p>
          : <p>{checking ? 'در حال بررسی وضعیت دسترسی…' : 'دسترسی فعال پرو برای این رسید تأیید نشد. برای این سفارش دوباره پرداخت نکن.'}</p>}
      </div>
    </div>
    <dl className="pro-receipt-details">
      <div><dt>مبلغ پرداخت‌شده</dt><dd><bdi>{money(amountRial)}</bdi></dd></div>
      <div><dt>شمارهٔ رسید</dt><dd><bdi>{paymentID}</bdi></dd></div>
    </dl>
    {receipt ? <PlanComparison/> : null}
    <div className="pro-receipt-actions">
      {!receipt && !checking ? <Button variant="outline" onClick={() => setRevision(value => value + 1)}>بررسی دوبارهٔ دسترسی</Button> : null}
      {receipt ? <Button asChild><a href="/">رفتن به دفتر من</a></Button> : null}
      <Button asChild variant={receipt ? 'outline' : 'default'}><a href="/provider/subscription/">بازگشت به اشتراک</a></Button>
    </div>
  </section>;
}
