"use client";
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { createClient, type Realm, RequestError } from '@/lib/api/client';
import { notifySession, safeNext } from '@/lib/api/auth';
import type { AuthProfile, OTPChallenge } from '@/lib/api/contract';

export default function Login() {
 const search=useSearchParams();
 const [realm,setRealm]=useState<Realm>(search.get('realm')==='customer'?'customer':'provider');
 const [phone,setPhone]=useState('');const [code,setCode]=useState('');
 const [challenge,setChallenge]=useState<OTPChallenge|null>(null);
 const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [error,setError]=useState<Error|null>(null);const [now,setNow]=useState(Date.now());
 const client=useRef(createClient());const codeInput=useRef<HTMLInputElement>(null);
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
  try {await client.current.request<AuthProfile>(`/v1/${realm}/auth/otp/verify`,{method:'POST',body:{challenge_id:challenge.challenge_id,code}});notifySession(realm);window.location.assign(safeNext(search.get('next'),realm));}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e);setBusy(false);lock.current=false}
 }
 return <AppShell title="ورود به وقتی"><div className="auth-panel">
  <p className="auth-intro">با شمارهٔ موبایل خودت وارد شو. رمز عبور لازم نیست.</p>
  {!challenge?<form onSubmit={e=>{e.preventDefault();void requestCode()}}>
   <fieldset disabled={busy} className="realm-choice"><legend>چطور از وقتی استفاده می‌کنی؟</legend>
    {(['customer','provider'] as const).map(value=><label key={value}><input type="radio" name="realm" value={value} checked={realm===value} onChange={()=>{setRealm(value);setError(null)}} />{value==='customer'?'مشتری هستم':'آرایشگر هستم'}</label>)}
   </fieldset>
   <label>شمارهٔ موبایل<input type="tel" inputMode="tel" autoComplete="tel" dir="ltr" placeholder="0912 345 6789" maxLength={32} value={phone} onChange={e=>setPhone(e.target.value)} required disabled={busy} /></label>
   <Button type="submit" disabled={busy||!phone.trim()}>{busy?'در حال ارسال…':'دریافت کد ورود'}</Button>
  </form>:<form onSubmit={e=>{e.preventDefault();void verify()}}>
   <p>کد ورود برای <bdi dir="ltr">{phone}</bdi> فرستاده شد.</p>
   {challenge.test_mode?<p className="test-notice" role="note">محیط آزمایشی محلی — پیامک واقعی ارسال نمی‌شود. کد آزمایش: <bdi>123456</bdi></p>:null}
   <label>کد شش‌رقمی<input ref={codeInput} inputMode="numeric" autoComplete="one-time-code" dir="ltr" maxLength={6} value={code} onChange={e=>setCode(e.target.value.replace(/[^0-9۰-۹٠-٩]/g,''))} required disabled={busy} aria-describedby="code-help" /></label>
   <p id="code-help">{expired?'اعتبار کد تمام شد. کد تازه بگیر.':'کد تا دو دقیقه اعتبار دارد.'}</p>
   <Button type="submit" disabled={busy||code.length!==6||expired}>{busy?'در حال بررسی…':'تأیید و ورود'}</Button>
   <Button type="button" variant="outline" disabled={busy||resend>0} onClick={()=>void requestCode()}>{resend>0?`ارسال دوباره تا ${resend.toLocaleString('fa-IR')} ثانیه`:'ارسال دوبارهٔ کد'}</Button>
   <button type="button" className="auth-text-button" disabled={busy} onClick={()=>{setChallenge(null);setCode('');setError(null)}}>تغییر شماره یا نوع حساب</button>
  </form>}
  <RequestState error={error} />
  {error instanceof RequestError && error.status===429?<p>محدودیت ارسال برای حفاظت از شمارهٔ شماست. پس از پایان محدودیت دوباره تلاش کنید.</p>:null}
  <Link className="auth-text-button" href="/">بازگشت به صفحهٔ اصلی</Link>
 </div></AppShell>
}
