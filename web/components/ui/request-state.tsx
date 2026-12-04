"use client";
import { useEffect, useState } from 'react';
import { RequestError } from '@/lib/api/client';
import { Loading } from './loading';
import { Button } from './button';

export function RequestState({ pending, error, retry }: { pending?: boolean; error?: Error | null; retry?: () => void }) {
 const request = error instanceof RequestError ? error : null;
 const [remaining, setRemaining] = useState(0);
 useEffect(() => {
  const wait = request?.status === 429 ? request.retryAfter ?? 0 : 0, until = Date.now() + wait * 1000;
  setRemaining(wait);
  if (!wait) return;
  const timer = setInterval(() => {
   const left = Math.max(0, Math.ceil((until - Date.now()) / 1000));
   setRemaining(left);
   if (!left) clearInterval(timer);
  }, 1000);
  return () => clearInterval(timer);
 }, [error]);
 if (pending) return <Loading label="در حال دریافت اطلاعات…" size="sm" layout="inline" align="start"/>;
 if (!error || error.name === 'AbortError') return null;
 const unknown = request?.outcomeUnknown || request?.code === 'command.in_flight';
 const message = error.message;
 // Business errors are localized; exception text and malformed proxy responses are not.
 const readable = /[آ-ی]/.test(message) && !/[<>\n]/.test(message) && message.length <= 280;
 const reference = request && /^[\w.-]{1,96}$/.test(request.requestID) ? request.requestID : '';
 return <div className="request-state state-enter" role="alert">
  <p>{readable ? message : unknown ? 'نتیجهٔ درخواست مشخص نیست.' : 'این بخش در دسترس نیست. دوباره تلاش کن.'}</p>
  {retry ? <Button variant="outline" type="button" disabled={remaining > 0} onClick={retry}>{remaining > 0 ? `تلاش دوباره پس از ${remaining.toLocaleString('fa-IR')} ثانیه` : unknown ? 'بررسی وضعیت' : 'تلاش دوباره'}</Button> : null}
  {reference ? <p className="request-reference">شناسهٔ پیگیری: <bdi>{reference}</bdi></p> : null}
 </div>;
}
