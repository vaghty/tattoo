"use client";
import { Skeleton } from '@/components/ui/skeleton';
import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { notifySession } from '@/lib/api/auth';
import { type Realm } from '@/lib/api/client';
import { useSession } from './session-provider';
import { useRouter } from 'next/navigation';

export default function Account({realm}:{realm:Realm}) {
 const {session,profile,status,suspended,error:sessionError}=useSession(realm);
 const router=useRouter();const [name,setName]=useState('');
 const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState(false);
 const path=realm==='provider'?'/provider/account/':'/account/';
 const loading=status==='unknown'||suspended;
 function login(){router.replace(`/login/?realm=${realm}&next=${encodeURIComponent(path)}`)}
 async function load(){setError(null);await session.ensure(true)}
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{if(status==='anonymous')router.replace(`/login/?realm=${realm}&next=${encodeURIComponent(path)}`)},[status,realm,path,router]);
 useEffect(()=>{setName(profile?.name??'')},[profile?.id,profile?.name]);
 async function save(){
  if(lock.current||!profile)return;lock.current=true;setBusy(true);setError(null);setSaved(false);
  try{session.setProfile(await session.api.call<import('@/lib/api/contract').AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version:profile.version}));setSaved(true)}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{lock.current=false;setBusy(false)}
 }
 async function logout(){
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);session.suspend();setName('');
  try{await session.api.logout();session.reset('anonymous');notifySession(realm);login()}
  catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e);lock.current=false;setBusy(false)}
 }
 return <AppShell title={realm==='provider'?'حساب آرایشگر':'حساب من'}><div className="auth-panel">{realm==='provider'?<Link className="auth-text-button" href="/provider/profile/">بازگشت به پروفایل آرایشگاه</Link>:null}
  {loading?<Skeleton label="در حال بررسی ورود…" variant="form"/>:null}
  <RequestState error={error??sessionError} retry={()=>void load()} />
  {profile&&status==='authenticated'&&!loading?<>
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
