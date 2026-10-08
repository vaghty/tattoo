"use client";
import { useEffect, useState } from 'react';
import { RequestError } from '@/lib/api/client';
import { Loading } from './loading';
import { Button } from './button';

export function RequestState({ pending, error, retry }: { pending?: boolean; error?: Error | null; retry?: () => void }) {
  const [remaining, setRemaining] = useState(0);
  useEffect(() => {
    const seconds = error instanceof RequestError && error.status === 429 ? error.retryAfter ?? 0 : 0;
    const until = Date.now() + seconds * 1000;
    setRemaining(seconds);
    if (!seconds) return;
    const timer = setInterval(() => setRemaining(Math.max(0, Math.ceil((until - Date.now()) / 1000))), 1000);
    return () => clearInterval(timer);
  }, [error]);
  if (pending) return <Loading label="در حال دریافت اطلاعات…" size="sm" layout="inline" align="start"/>;
  if (!error || error.name === 'AbortError') return null;
  const unknown = error instanceof RequestError && error.outcomeUnknown;
  return <div className="request-state state-enter" role="alert">
    <p>{error.message}</p>
    {error instanceof RequestError && error.status === 412 ? <p>اطلاعات تغییر کرده است. نسخهٔ تازه را دریافت و با تغییرات خود مقایسه کنید.</p> : null}
    {error instanceof RequestError && error.status === 429 ? <p>کمی صبر کنید و دوباره تلاش کنید.</p> : null}
    {retry ? <Button variant="outline" type="button" disabled={remaining > 0} onClick={retry}>{remaining > 0 ? `تلاش دوباره پس از ${remaining.toLocaleString('fa-IR')} ثانیه` : unknown ? 'بررسی وضعیت' : 'تلاش دوباره'}</Button> : null}
    {error instanceof RequestError && error.requestID ? <p className="request-reference">شناسهٔ پیگیری: <bdi>{error.requestID}</bdi></p> : null}
  </div>;
}
