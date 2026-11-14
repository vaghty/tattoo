"use client";
import { useEffect, useRef, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { SessionLoading } from '@/components/ui/loading';
import { createClient, RequestError } from '@/lib/api/client';
import { notifySession } from '@/lib/api/auth';
import { safeNext } from '@/lib/safe-next';
import { useSession } from './session-provider';
import type { AuthProfile, OTPChallenge } from '@/lib/api/contract';

export default function Login() {
 const search=useSearchParams();const router=useRouter();const {session,status,suspended,error:sessionError}=useSession('provider');
 const realm='provider' as const;
 const [phone,setPhone]=useState('');const [code,setCode]=useState('');
 const [challenge,setChallenge]=useState<OTPChallenge|null>(null);
 const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [error,setError]=useState<Error|null>(null);const [now,setNow]=useState(Date.now());
 const client=useRef(createClient());const codeInput=useRef<HTMLInputElement>(null);
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{if(status!=='authenticated')return;let live=true;const code=search.get('ref');void(async()=>{try{if(code)await session.api.call('/v1/provider/referral',{method:'POST',body:{code},key:'referral:'+code});if(live)router.replace(safeNext(search.get('next'),'provider'))}catch(e){if(live)setError(e as Error)}})();return()=>{live=false}},[status,search,router,session]);
 useEffect(()=>{const c=client.current;return()=>c.dispose()},[]);
 useEffect(()=>{if(!challenge)return;codeInput.current?.focus();const timer=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(timer)},[challenge]);
 const resend=Math.max(0,Math.ceil(((challenge?Date.parse(challenge.resend_at):0)-now)/1000));
 const expired=challenge?now>=Date.parse(challenge.expires_at):false;
 async function requestCode() {
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);
  try {const result=await client.current.request<OTPChallenge>(`/v1/${realm}/auth/otp/request`,{method:'POST',body:{phone}});setCode('');setChallenge(result);setNow(Date.now());}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}
 }
 async function verify() {
  if(lock.current||!challenge)return;lock.current=true;setBusy(true);setError(null);
  try {await client.current.request<AuthProfile>(`/v1/${realm}/auth/otp/verify`,{method:'POST',body:{challenge_id:challenge.challenge_id,code}});notifySession(realm);await session.ensure(true);}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e);setBusy(false);lock.current=false}
 }
 if(status==='authenticated'&&error)return <AppShell title="ثبت معرفی"><RequestState error={error}/><Button onClick={()=>router.replace('/provider/')}>ادامه بدون تغییر معرف</Button></AppShell>;
 if(status==='unknown'||status==='authenticated'||suspended)return <SessionLoading/>;
 if(status==='error')return <AppShell title="بررسی حساب"><div className="auth-panel"><RequestState error={sessionError} retry={()=>void session.ensure(true)}/><Link className="auth-text-button" href="/landing/">بازگشت به وقتی</Link></div></AppShell>;
 return <AppShell title="ورود آرایشگر به وقتی"><div className="auth-panel">
  {search.get('ref')?<p className="notice">کد معرفی کسب‌وکار: <bdi>{search.get('ref')}</bdi></p>:null}<p className="auth-intro">با شمارهٔ موبایلت وارد دفتر آرایشگاه شو و نوبت‌های امروزت را ببین.</p>
  {!challenge?<form onSubmit={e=>{e.preventDefault();void requestCode()}}>
   <label>شمارهٔ موبایل<input type="tel" inputMode="tel" autoComplete="tel" dir="ltr" placeholder="0912 345 6789" maxLength={32} value={phone} onChange={e=>setPhone(e.target.value)} required disabled={busy} /></label>
   <Button type="submit" disabled={busy||!phone.trim()}>{busy?'در حال ارسال…':'دریافت کد ورود'}</Button>
  </form>:<form onSubmit={e=>{e.preventDefault();void verify()}}>
   <p>کد ورود برای <bdi dir="ltr">{phone}</bdi> فرستاده شد.</p>
   {challenge.test_mode?<p className="test-notice" role="note">محیط آزمایشی محلی — پیامک واقعی ارسال نمی‌شود. کد آزمایش: <bdi>123456</bdi></p>:null}
   <label>کد شش‌رقمی<input ref={codeInput} inputMode="numeric" autoComplete="one-time-code" dir="ltr" maxLength={6} value={code} onChange={e=>setCode(e.target.value.replace(/[^0-9۰-۹٠-٩]/g,''))} required disabled={busy} aria-describedby="code-help" /></label>
   <p id="code-help">{expired?'اعتبار کد تمام شد. کد تازه بگیر.':'کد تا دو دقیقه اعتبار دارد.'}</p>
   <Button type="submit" disabled={busy||code.length!==6||expired}>{busy?'در حال بررسی…':'تأیید و ورود'}</Button>
   <Button type="button" variant="outline" disabled={busy||resend>0} onClick={()=>void requestCode()}>{resend>0?`ارسال دوباره تا ${resend.toLocaleString('fa-IR')} ثانیه`:'ارسال دوبارهٔ کد'}</Button>
   <button type="button" className="auth-text-button" disabled={busy} onClick={()=>{setChallenge(null);setCode('');setError(null)}}>تغییر شماره</button>
  </form>}
  <RequestState error={error} />
  {error instanceof RequestError && error.status===429?<p>محدودیت ارسال برای حفاظت از شمارهٔ شماست. پس از پایان محدودیت دوباره تلاش کنید.</p>:null}
  <Link className="auth-text-button" href="/landing/">بازگشت به صفحهٔ اصلی</Link>
 </div></AppShell>
}
