"use client";

import { useEffect, useRef, useState } from 'react';
import { createClient } from '@/lib/api/client';
import { dynamicVersion } from '@/lib/catalogue-version';
import { catalogueDeadline } from '@/lib/catalogue-clock';
import type { PlanCatalogue } from '@/lib/subscription';
import { parseLegacyPlanCatalogue } from '@/lib/subscription-legacy';

export function usePublicPlans(enabled = true) {
  const [attempt, setAttempt] = useState(0);
  const [catalogue, setCatalogue] = useState<PlanCatalogue | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(enabled);
  const deadline=useRef(0);

  useEffect(() => {
    if (!enabled) return;
    const client = createClient();
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    setCatalogue(null);
    const requestStarted=performance.now();
    void client.request<unknown>('/v1/public/plans', { signal: controller.signal }).then(async result => {
      if (controller.signal.aborted) return;
      const dynamic = typeof result === 'object' && result !== null && 'catalogue_version' in result && result.catalogue_version === dynamicVersion;
      // Legacy public offers do not download the dynamic presentation chunk.
      const parser = dynamic ? (await import(/* webpackChunkName: "pro-preview" */ './dynamic-plan-comparison')).parsePlanCatalogue : parseLegacyPlanCatalogue;
      if (controller.signal.aborted) return;
      const value = parser(result);
      if (!value) throw new Error('تعرفه‌ها دریافت نشدند. دوباره تلاش کن.');
      if(value.catalogue_version===dynamicVersion){
        // Bound by the database snapshot and conservatively count the complete
        // request latency. Browser wall-clock skew cannot extend the display.
        deadline.current=catalogueDeadline(requestStarted,value.as_of!,value.next_known_change_at);
        if(deadline.current<=performance.now())throw new Error('تعرفه تغییر کرده است. دوباره دریافت کن.');
      }
      setCatalogue(value);
    }).catch(cause => {
      if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause);
    }).finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => { controller.abort(); client.dispose(); };
  }, [enabled, attempt]);

  useEffect(() => {
    if (!enabled || catalogue?.catalogue_version !== dynamicVersion) return;
    const refresh = () => { setCatalogue(null); setLoading(true); setAttempt(n => n + 1); };
    const onVisible = () => { if (document.visibilityState === 'visible') refresh(); };
    const delay = Math.max(0, deadline.current-performance.now());
    const timer = window.setTimeout(refresh, delay);
    document.addEventListener('visibilitychange', onVisible);
    window.addEventListener('focus', onVisible);
    return () => { window.clearTimeout(timer); document.removeEventListener('visibilitychange', onVisible); window.removeEventListener('focus', onVisible); };
  }, [enabled, catalogue]);

  return { catalogue: enabled ? catalogue : null, loading: enabled && loading, error: enabled ? error : null, retry: () => setAttempt(n => n + 1) };
}
