"use client";
import { useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { createClient } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import './money.css';
export function Unsubscribe(){const search=useSearchParams(),api=useRef(createClient());const [done,setDone]=useState(false),[busy,setBusy]=useState(false),[error,setError]=useState<Error|null>(null);return <main id="main" className="money-page"><section className="money-card money-payment"><img src="/logo.svg" width={40} height={40} alt="وقتی"/><h1>لغو دریافت پیامک</h1><p>{done?'دیگر پیامک تبلیغاتی این آرایشگاه را دریافت نمی‌کنی.':'با تأیید، دریافت پیامک تبلیغاتی این آرایشگاه متوقف می‌شود.'}</p><RequestState error={error}/>{!done&&!search.get('token')?<p role="alert">این لینک کامل نیست. لینک لغو دریافت را از پیامک آرایشگاه باز کن.</p>:null}{!done?<Button disabled={busy||!search.get('token')} onClick={()=>{setBusy(true);setError(null);void api.current.request('/v1/public/sms/unsubscribe',{method:'POST',body:{token:search.get('token')}}).then(()=>setDone(true)).catch(setError).finally(()=>setBusy(false))}}>تأیید لغو دریافت</Button>:null}</section></main>}
