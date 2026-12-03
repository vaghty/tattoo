"use client";

import { useEffect, useState } from 'react';
import { BadgeCheck } from 'lucide-react';
import type { ProviderSubscription } from '@/lib/api/contract';
import { subscriptionInstant } from '@/lib/subscription';
import { money } from '@/lib/money-format';
import { Button } from '@/components/ui/button';
import { PlanComparison } from './plan-comparison';
import './receipt.css';

type ReceiptAPI = { call: <T>(path: string, options: { fresh: boolean; signal: AbortSignal }) => Promise<T> };
type Receipt = { until: string | null };

export function ProPurchaseReceipt({ api, orderID, paymentID, amountRial }: {
  api: ReceiptAPI; orderID: string; paymentID: string; amountRial: string;
}) {
  const [receipt, setReceipt] = useState<Receipt | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    setReceipt(null);
    void api.call<ProviderSubscription>('/v1/provider/subscription', { fresh: true, signal: controller.signal }).then(snapshot => {
      if (controller.signal.aborted || !snapshot || !Array.isArray(snapshot.orders)) return;
      const order = snapshot.orders.find(item => item && item.id === orderID && item.plan === 'pro' && item.state === 'paid');
      if (!order) return;
      const until = snapshot.plan === 'pro' && typeof snapshot.pro_until === 'string'
        && Date.parse(snapshot.pro_until) > Date.parse(snapshot.server_now) ? snapshot.pro_until : null;
      setReceipt({ until });
    }).catch(() => {
      // The generic verified payment receipt and account link remain available.
      // An unavailable entitlement read must never look like activation.
    });
    return () => controller.abort();
  }, [api, orderID]);

  return <section className={'money-card money-payment pro-receipt-card' + (receipt ? ' pro-receipt' : '')} aria-labelledby="pro-receipt-title">
    <div className="pro-receipt-heading" role="status">
      <span><BadgeCheck size={26} aria-hidden="true"/></span>
      <div>
        <h2 id="pro-receipt-title">{receipt?.until ? 'اشتراک پرو فعاله' : 'پرداخت اشتراک تأیید شد'}</h2>
        {receipt?.until ? <p>اعتبار دسترسی تا <time dateTime={receipt.until}>{subscriptionInstant(receipt.until)}</time></p>
          : <p>زمان دوره را در بخش اشتراک من ببین.</p>}
      </div>
    </div>
    <dl className="pro-receipt-details">
      <div><dt>مبلغ پرداخت‌شده</dt><dd><bdi>{money(amountRial)}</bdi></dd></div>
      <div><dt>شمارهٔ رسید</dt><dd><bdi>{paymentID}</bdi></dd></div>
    </dl>
    {receipt ? <PlanComparison/> : null}
    <div className="pro-receipt-actions">
      {receipt ? <Button asChild><a href="/">رفتن به دفتر من</a></Button> : null}
      <Button asChild variant={receipt ? 'outline' : 'default'}><a href="/provider/subscription/">بازگشت به اشتراک</a></Button>
    </div>
  </section>;
}
