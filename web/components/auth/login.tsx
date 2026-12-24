"use client";
import { useEffect, useRef, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { SessionLoading } from '@/components/ui/loading';
import { createClient, RequestError } from '@/lib/api/client';
import { notifySession } from '@/lib/api/session-cookie';
import { safeNext } from '@/lib/safe-next';
import { checkoutURL, readCheckoutSelection } from '@/lib/checkout-links';
import { useSession } from './session-provider';
import { useOTP } from './use-otp';
import { recoverOTPProfile } from './recover-otp';
import type { AuthProfile, OTPChallenge } from '@/lib/api/contract';

export default function Login() {
 const search=useSearchParams();const router=useRouter();const {session,status,suspended,error:sessionError}=useSession('provider');
 const realm='provider' as const;
 const [phone,setPhone]=useState('');
 const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [error,setError]=useState<Error|null>(null);const [now,setNow]=useState(Date.now());
 const client=useRef(createClient());const codeInput=useRef<HTMLInputElement>(null);
 const otp=useOTP(verify,busy);
 const {challenge,code}=otp;
 useEffect(()=>{void session.ensure()},[session]);
 // Previously distributed agent links landed here with a top-level ref.
 // Move those links to checkout; reaching the login page must not claim a buyer.
 const legacyInvite = search.has('ref') && !search.has('next');
 useEffect(()=>{
  if(legacyInvite){router.replace(checkoutURL(readCheckoutSelection(search)));return}
  if(status==='authenticated')router.replace(safeNext(search.get('next'),'provider'));
 },[legacyInvite,status,search,router]);
 useEffect(()=>{const c=client.current;return()=>c.dispose()},[]);
 useEffect(()=>{if(!challenge)return;codeInput.current?.focus();const timer=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(timer)},[challenge]);
 useEffect(()=>{if(challenge&&error&&!busy)codeInput.current?.focus()},[challenge,error,busy]);
 const resend=Math.max(0,Math.ceil(((challenge?Date.parse(challenge.resend_at):0)-now)/1000));
 const expired=challenge?now>=Date.parse(challenge.expires_at):false;
 async function requestCode() {
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);
  const reception=otp.startReception();
  try {const result=await client.current.request<OTPChallenge>(`/v1/${realm}/auth/otp/request`,{method:'POST',body:{phone}});otp.acceptChallenge(reception,result);setNow(Date.now());}
  catch(e){otp.stopReceiving();if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}
 }
 async function verify(challengeID:string,value:string) {
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);
  try {
   await client.current.request<AuthProfile>(`/v1/${realm}/auth/otp/verify`,{method:'POST',body:{challenge_id:challengeID,code:value}})
    .catch(failure=>recoverOTPProfile(failure,phone,realm,()=>client.current.request<AuthProfile>('/v1/provider/profile')));
   notifySession(realm);
   await session.ensure(true);
   if(session.getSnapshot().status==='anonymous')setError(new Error('ورود به حساب تأیید نشد. کوکی‌های مرورگر را بررسی کن و کد تازه بگیر.'));
  } catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}
  finally{lock.current=false;setBusy(false)}
 }
 if(legacyInvite||status==='unknown'||status==='authenticated'||suspended)return <SessionLoading/>;
 if(status==='error')return <AppShell title="بررسی حساب"><div className="auth-panel"><RequestState error={sessionError} retry={()=>void session.ensure(true)}/><Link className="auth-text-button" href="/landing/">بازگشت به وقتی</Link></div></AppShell>;
 return <AppShell title="ورود کسب‌وکار به وقتی"><div className="auth-panel">
  <p className="auth-intro">با شمارهٔ موبایلت وارد دفتر کسب‌وکارت شو و نوبت‌های امروزت را ببین.</p>
  {!challenge?<form onSubmit={e=>{e.preventDefault();void requestCode()}}>
   <label>شمارهٔ موبایل<input type="tel" inputMode="tel" autoComplete="tel" dir="ltr" placeholder="0912 345 6789" maxLength={32} value={phone} onChange={e=>setPhone(e.target.value)} required disabled={busy} /></label>
   <Button type="submit" disabled={busy||!phone.trim()}>{busy?'در حال ارسال…':'دریافت کد ورود'}</Button>
  </form>:<form onSubmit={e=>{e.preventDefault();void otp.submit(true)}}>
   <p>کد ورود برای <bdi dir="ltr">{phone}</bdi> فرستاده شد.</p>
   {challenge.test_mode?<p className="test-notice" role="note">محیط آزمایشی محلی — پیامک واقعی ارسال نمی‌شود. کد آزمایش: <bdi>123456</bdi></p>:null}
   <label>کد شش‌رقمی<input ref={codeInput} inputMode="numeric" autoComplete="one-time-code" dir="ltr" value={code} onChange={e=>otp.changeCode(e.target.value)} required disabled={busy} aria-describedby="code-help" /></label>
   <p id="code-help">{expired?'اعتبار کد تمام شد. کد تازه بگیر.':code.length>6?'کد باید شش‌رقمی باشد.':'با کامل شدن کد، ورود خودکار ادامه پیدا می‌کند.'}</p>
   <Button type="submit" disabled={busy||code.length!==6||expired}>{busy?'در حال بررسی…':'تأیید و ورود'}</Button>
   <Button type="button" variant="outline" disabled={busy||resend>0} onClick={()=>void requestCode()}>{resend>0?`ارسال دوباره تا ${resend.toLocaleString('fa-IR')} ثانیه`:'ارسال دوبارهٔ کد'}</Button>
   <button type="button" className="auth-text-button" disabled={busy} onClick={()=>{otp.clearChallenge();setError(null)}}>تغییر شماره</button>
  </form>}
  <RequestState error={error} />
  {error instanceof RequestError && error.status===429?<p>محدودیت ارسال برای حفاظت از شمارهٔ شماست. پس از پایان محدودیت دوباره تلاش کنید.</p>:null}
  <Link className="auth-text-button" href="/landing/">بازگشت به صفحهٔ اصلی</Link>
 </div></AppShell>
}
