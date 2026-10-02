"use client";
import { Skeleton } from '@/components/ui/skeleton';
import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { authClient, notifySession } from '@/lib/api/auth';
import { RequestError, type Realm } from '@/lib/api/client';
import type { AuthProfile } from '@/lib/api/contract';

export default function Account({realm}:{realm:Realm}) {
 const [profile,setProfile]=useState<AuthProfile|null>(null);const [name,setName]=useState('');
 const [busy,setBusy]=useState(false);const lock=useRef(false);const [loading,setLoading]=useState(true);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState(false);
 const client=useRef(authClient(realm));const path=realm==='provider'?'/provider/account/':'/account/';
 function login(){window.location.replace(`/login/?realm=${realm}&next=${encodeURIComponent(path)}`)}
 async function load(preserveDraft=false) {
  setLoading(true);setError(null);
  try{const p=await client.current.profile();setProfile(p);if(!preserveDraft)setName(p.name)}
  catch(e){if(e instanceof RequestError&&e.status===401){setProfile(null);login()}else if(e instanceof Error&&e.name!=='AbortError'){setProfile(null);setError(e)}}finally{setLoading(false)}
 }
 useEffect(()=>{
  void load();const c=client.current;
  const channel='BroadcastChannel' in window?new BroadcastChannel('barbers-session'):null;
  if(channel)channel.onmessage=e=>{if(e.data?.realm===realm){c.dispose();setProfile(null);setName('');login()}};
  const visibility=()=>{if(document.visibilityState==='hidden'){c.dispose();setProfile(null)}else void load()};
  document.addEventListener('visibilitychange',visibility);
  return()=>{c.dispose();channel?.close();document.removeEventListener('visibilitychange',visibility)};
  // The mounted realm owns one client; late reads are discarded on unmount.
  // eslint-disable-next-line react-hooks/exhaustive-deps
 },[realm]);
 async function save(){
  if(lock.current||!profile)return;lock.current=true;setBusy(true);setError(null);setSaved(false);
  try{setProfile(await client.current.save(name,profile.version));setSaved(true);window.dispatchEvent(new Event('barbers-session'))}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}
 }
 async function logout(){
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);setProfile(null);setName('');
  try{await client.current.logout();client.current.dispose();notifySession(realm);login()}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e);lock.current=false;setBusy(false)}
 }
 return <AppShell title={realm==='provider'?'حساب آرایشگر':'حساب من'}><div className="auth-panel">{realm==='provider'?<Link className="auth-text-button" href="/provider/profile/">بازگشت به پروفایل آرایشگاه</Link>:null}
  {loading?<Skeleton label="در حال بررسی ورود…" variant="form"/>:null}
  <RequestState error={error} retry={()=>void load(Boolean(profile))} />
  {profile&&!loading?<>
   {profile.test_mode?<p className="test-notice">محیط آزمایشی محلی — پیامک واقعی ارسال نشده است.</p>:null}
   <p>شمارهٔ تأییدشده: <bdi dir="ltr">{profile.phone}</bdi></p>
   <form onSubmit={e=>{e.preventDefault();void save()}}>
    <label>نام و نام خانوادگی<input autoComplete="name" maxLength={100} value={name} onChange={e=>{setName(e.target.value);setSaved(false)}} disabled={busy}/></label>
    <Button type="submit" disabled={busy||name===profile.name}>{busy?'در حال ذخیره…':'ذخیرهٔ نام'}</Button>
   </form>
   {saved?<p role="status" className="auth-success">نام ذخیره شد.</p>:null}
   <Button type="button" variant="outline" disabled={busy} onClick={()=>void logout()}>خروج از حساب</Button>
  </>:null}
 </div></AppShell>
}
