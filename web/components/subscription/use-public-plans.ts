"use client";

import { useEffect, useState } from 'react';
import { createClient } from '@/lib/api/client';
import { parsePlanCatalogue, type PlanCatalogue } from '@/lib/subscription';

export function usePublicPlans(enabled = true) {
  const [attempt, setAttempt] = useState(0);
  const [catalogue, setCatalogue] = useState<PlanCatalogue | null>(null);
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(enabled);

  useEffect(() => {
    if (!enabled) return;
    const client = createClient();
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    setCatalogue(null);
    void client.request<unknown>('/v1/public/plans', { signal: controller.signal }).then(result => {
      if (controller.signal.aborted) return;
      const value = parsePlanCatalogue(result);
      if (!value) throw new Error('تعرفه‌ها دریافت نشدند. دوباره تلاش کن.');
      setCatalogue(value);
    }).catch(cause => {
      if (!controller.signal.aborted && cause instanceof Error && cause.name !== 'AbortError') setError(cause);
    }).finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => { controller.abort(); client.dispose(); };
  }, [enabled, attempt]);

  return { catalogue: enabled ? catalogue : null, loading: enabled && loading, error: enabled ? error : null, retry: () => setAttempt(n => n + 1) };
}
