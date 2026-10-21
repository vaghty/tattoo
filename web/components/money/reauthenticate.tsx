"use client";
import { useEffect, useRef, useState } from 'react';
import { createClient, RequestError } from '@/lib/api/client';
import { notifySession } from '@/lib/api/auth';
import type { AuthProfile, OTPChallenge } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { digits, type MoneyAPI } from './shared';

// Reuses the existing OTP login boundary for the current provider. No logout,
// new authentication endpoint, or automatic replay of the financial command.
export function FinanceReauthenticate({api,error,onReady}:{api:MoneyAPI;error:Error|null;onReady:()=>void}){
 const client=useRef(createClient()),lock=useRef(false);
 const [challenge,setChallenge]=useState<OTPChallenge|null>(null),[code,setCode]=useState(''),[busy,setBusy]=useState(false),[failure,setFailure]=useState<Error|null>(null),[now,setNow]=useState(Date.now());
 useEffect(()=>{const c=client.current;return()=>c.dispose()},[]);
 useEffect(()=>{if(!challenge)return;const timer=setInterval(()=>setNow(Date.now()),1000);return()=>clearInterval(timer)},[challenge]);
 if(!(error instanceof RequestError)||error.code!=='money.fresh_auth_required')return null;
 async function run(action:()=>Promise<void>){if(lock.current)return;lock.current=true;setBusy(true);setFailure(null);try{await action()}catch(e){setFailure(e as Error)}finally{lock.current=false;setBusy(false)}}
 return <section className="money-card" aria-label="تأیید دوبارهٔ هویت"><h3>تأیید دوبارهٔ شماره</h3><p>برای ادامهٔ عملیات مالی یک کد تازه بگیر. پس از تأیید، درخواستت را دوباره ثبت کن.</p><RequestState error={failure}/>{!challenge?<Button disabled={busy} onClick={()=>void run(async()=>{const profile=await api.call<AuthProfile>('/v1/provider/profile',{fresh:true});setChallenge(await client.current.request<OTPChallenge>('/v1/provider/auth/otp/request',{method:'POST',body:{phone:profile.phone}}))})}>دریافت کد تازه</Button>:<form onSubmit={e=>{e.preventDefault();void run(async()=>{await client.current.request<AuthProfile>('/v1/provider/auth/otp/verify',{method:'POST',body:{challenge_id:challenge.challenge_id,code}});notifySession('provider',{revalidate:true});setChallenge(null);setCode('');onReady()})}}><label className="money-field">کد تأیید<input inputMode="numeric" autoComplete="one-time-code" dir="ltr" maxLength={6} value={code} onChange={e=>setCode(digits(e.target.value).replace(/\D/g,''))}/></label>{challenge.test_mode?<p>کد آزمایشی: 123456</p>:null}<Button disabled={busy||code.length!==6}>تأیید شماره</Button><Button type="button" variant="outline" disabled={busy||now<Date.parse(challenge.resend_at)} onClick={()=>{setChallenge(null);setCode('')}}>کد تازه</Button></form>}</section>
}
