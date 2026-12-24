"use client";
import { useEffect, useRef, useState } from 'react';
import { authClient, notifySession } from '@/lib/api/auth';
import { createClient } from '@/lib/api/client';
import type { AuthProfile, OTPChallenge } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { useOTP } from '@/components/auth/use-otp';
import { recoverOTPProfile } from '@/components/auth/recover-otp';
export function CustomerAuth({onReady,autoContinueKnownName=false,allowUnnamed=false}:{onReady:(profile:AuthProfile)=>void;autoContinueKnownName?:boolean;allowUnnamed?:boolean}) {
 const api=useRef(createClient()),session=useRef(authClient('customer')),lock=useRef(false);
 const announceOwnVerification=useRef(false), invalidateRead=useRef(()=>{}), accountEpoch=useRef(0), codeInput=useRef<HTMLInputElement>(null);
 const [profile,setProfile]=useState<AuthProfile|null>(null),[checking,setChecking]=useState(true),[phone,setPhone]=useState(''),[name,setName]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState<Error|null>(null),[now,setNow]=useState(Date.now());
 const otp=useOTP(verify,busy||checking||Boolean(profile));
 const {challenge,code}=otp;
 useEffect(()=>{const a=api.current,s=session.current;let live=true,epoch=0,controller:AbortController|null=null;
 const refresh=()=>{controller?.abort();const ownEpoch=++epoch;setChecking(true);setProfile(null);if(document.visibilityState==='hidden')return;const read=new AbortController();controller=read;void s.call<AuthProfile>('/v1/customer/profile',{signal:read.signal}).then(p=>{if(live&&ownEpoch===epoch&&!read.signal.aborted){s.bind(p);setProfile(p);setName(p.name)}}).catch(()=>{}).finally(()=>{if(live&&ownEpoch===epoch&&!read.signal.aborted)setChecking(false)})};
 invalidateRead.current=()=>{++epoch;controller?.abort()};
 const changed=(event:Event)=>{if(!announceOwnVerification.current&&(event as CustomEvent<{realm?:string}>).detail?.realm==='customer'){accountEpoch.current++;otp.clearChallenge();refresh()}};
 const channel='BroadcastChannel' in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=e=>{if(e.data?.realm==='customer'){accountEpoch.current++;otp.clearChallenge();refresh()}};document.addEventListener('visibilitychange',refresh);window.addEventListener('barbers-session',changed);refresh();return()=>{live=false;controller?.abort();channel?.close();document.removeEventListener('visibilitychange',refresh);window.removeEventListener('barbers-session',changed);a.dispose();s.dispose()}},[]);
 useEffect(()=>{if(!challenge)return;const t=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(t)},[challenge]);
 async function run(action:()=>Promise<void>){if(lock.current)return;lock.current=true;setBusy(true);setError(null);try{await action()}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}}
 function requestCode(){void run(async()=>{
  const reception=otp.startReception();
  try {
   otp.acceptChallenge(reception,await api.current.request<OTPChallenge>('/v1/customer/auth/otp/request',{method:'POST',body:{phone}}));
   setNow(Date.now());
  } catch(e) {otp.stopReceiving();throw e}
 })}
 async function verify(challengeID:string,value:string){
  await run(async()=>{
   const epoch=accountEpoch.current;
   let recovered=false;
   const p=await api.current.request<AuthProfile>('/v1/customer/auth/otp/verify',{method:'POST',body:{challenge_id:challengeID,code:value}}).catch(failure=>{
    if(epoch!==accountEpoch.current)throw new DOMException('Session changed','AbortError');
    recovered=true;
    return recoverOTPProfile(failure,phone,'customer',()=>api.current.request<AuthProfile>('/v1/customer/profile'))
   });
   if(epoch!==accountEpoch.current)return;
   invalidateRead.current();
   session.current.bind(p);setChecking(false);setProfile(p);setName(p.name);otp.clearChallenge();
   announceOwnVerification.current=true;
   try {notifySession('customer')} finally {announceOwnVerification.current=false}
   if(autoContinueKnownName&&!recovered&&p.name.trim())onReady(p);
  })
 }
 useEffect(()=>{if(challenge&&error&&!busy)codeInput.current?.focus()},[challenge,error,busy]);
 const resend=Math.max(0,Math.ceil(((challenge?Date.parse(challenge.resend_at):0)-now)/1000));
 return <div className="booking-auth"><p>برای ادامه، شمارهٔ موبایلت را تأیید کن.</p><RequestState error={error}/>{checking?<p role="status">در حال بررسی حساب مشتری…</p>:profile?<form onSubmit={e=>{e.preventDefault();void run(async()=>{const p=(profile.name||allowUnnamed)?profile:await session.current.save(name.trim(),profile.version);onReady(p)})}}><div className="booking-verified"><strong>{profile.name||'شماره تأیید شد'}</strong><bdi>{profile.phone.length>7?profile.phone.slice(0,4)+'••••'+profile.phone.slice(-3):profile.phone}</bdi><span>حساب مشتری</span></div>{!profile.name&&!allowUnnamed?<label>نام و نام خانوادگی<input value={name} maxLength={100} autoComplete="name" required onChange={e=>setName(e.target.value)}/></label>:null}<Button disabled={busy||(!profile.name&&!allowUnnamed&&!name.trim())}>{busy?'در حال بررسی…':'ادامه با این حساب'}</Button><button className="text-action" type="button" disabled={busy} onClick={()=>{void run(async()=>{await session.current.logout();notifySession('customer');setProfile(null);otp.clearChallenge()})}}>تغییر شماره</button></form>:!challenge?<form onSubmit={e=>{e.preventDefault();requestCode()}}><label>شمارهٔ موبایل<input autoFocus type="tel" inputMode="tel" dir="ltr" autoComplete="tel" placeholder="0912 345 6789" value={phone} maxLength={32} required onChange={e=>setPhone(e.target.value)}/></label><Button disabled={busy||!phone.trim()}>{busy?'در حال ارسال…':'دریافت کد تأیید'}</Button></form>:<form onSubmit={e=>{e.preventDefault();void otp.submit(true)}}><p>کد برای <bdi>{phone}</bdi> فرستاده شد.</p>{challenge.test_mode?<p className="test-notice">محیط آزمایشی؛ پیامک ارسال نمی‌شود. کد: <bdi>123456</bdi></p>:null}<label>کد تأیید<input ref={codeInput} autoFocus inputMode="numeric" autoComplete="one-time-code" dir="ltr" value={code} onChange={e=>otp.changeCode(e.target.value)} aria-describedby="customer-otp-help" disabled={busy}/></label><p id="customer-otp-help">{now>=Date.parse(challenge.expires_at)?'اعتبار کد تمام شد. کد تازه بگیر.':code.length>6?'کد باید شش‌رقمی باشد.':'با کامل شدن کد، شماره خودکار تأیید می‌شود.'}</p><Button disabled={busy||code.length!==6||now>=Date.parse(challenge.expires_at)}>{busy?'در حال تأیید…':'تأیید شماره'}</Button><Button type="button" variant="outline" disabled={busy||resend>0} onClick={requestCode}>{resend?`ارسال دوباره تا ${resend.toLocaleString('fa-IR')} ثانیه`:'ارسال دوبارهٔ کد'}</Button><button type="button" className="text-action" disabled={busy} onClick={()=>{otp.clearChallenge();setError(null)}}>تغییر شماره</button></form>}</div>;
}
