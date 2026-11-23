"use client";
import "@/components/ui/setup-controls.css";
import { Skeleton } from '@/components/ui/skeleton';
import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { SessionLoading } from '@/components/ui/loading';
const ProviderGate = dynamic(() => import('@/components/provider/shell').then(m => m.ProviderGate), { ssr: false, loading: () => <SessionLoading/> });
const CustomerAuth = dynamic(() => import('@/components/booking/customer-auth').then(m => m.CustomerAuth), { ssr: false, loading: () => <Skeleton variant="form" label="در حال آماده‌سازی ورود…"/> });
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { notifySession } from '@/lib/api/auth';
import { RequestError, type Realm } from '@/lib/api/client';
import type { AuthProfile, ProviderSubscription } from '@/lib/api/contract';
import { useSession, type SessionAPI } from './session-provider';
import { useRouter } from 'next/navigation';
import { AppearanceSettings } from '@/components/ui/appearance-settings';

function AccountPlan({ api }: { api: SessionAPI }) {
 const [plan, setPlan] = useState<ProviderSubscription | null>(null);
 const [failed, setFailed] = useState(false);
 useEffect(() => {
  const controller = new AbortController();
  void api.call<ProviderSubscription>('/v1/provider/subscription', {fresh:true,signal:controller.signal})
   .then(value => { if (!controller.signal.aborted) setPlan(value); })
   .catch(() => { if (!controller.signal.aborted) setFailed(true); });
  return () => controller.abort();
 }, [api]);
 return <section aria-label="طرح کسب‌وکار">
  <h2>{plan?.plan === 'pro' ? 'طرح پرو' : plan?.plan === 'basic' ? 'طرح پایهٔ رایگان' : 'اشتراک کسب‌وکار'}</h2>
  {plan?.plan === 'pro' && plan.pro_until ? <p>پایان دسترسی پرو: <time dateTime={plan.pro_until}>{new Intl.DateTimeFormat('fa-IR', {dateStyle:'long',timeStyle:'short',timeZone:'Asia/Tehran'}).format(new Date(plan.pro_until))}</time> به وقت تهران</p> : null}
  {failed ? <p>وضعیت طرح دریافت نشد.</p> : null}
  <Link href="/provider/subscription/">جزئیات اشتراک</Link>
 </section>;
}

export default function Account({realm}:{realm:Realm}) {
 const {session,profile,status,suspended,error:sessionError}=useSession(realm);
 const router=useRouter();const [name,setName]=useState('');
 const [busy,setBusy]=useState(false);const lock=useRef(false);const nameInput=useRef<HTMLInputElement>(null);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState(false);
 const path=realm==='provider'?'/provider/account/':'/account/';
 const loading=status==='unknown'||suspended;
 function login(){if(realm==='provider')router.replace(`/login/?next=${encodeURIComponent(path)}`)}
 async function load(){setError(null);await session.ensure(true)}
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{if(status==='anonymous'&&realm==='provider')router.replace(`/login/?realm=${realm}&next=${encodeURIComponent(path)}`)},[status,realm,path,router]);
 const previousProfile=useRef<{id:string;name:string}|null>(null);
 useEffect(()=>{const previous=previousProfile.current;setName(current=>!profile?'':previous?.id!==profile.id||current===(previous?.name??'')?profile.name:current);previousProfile.current=profile?{id:profile.id,name:profile.name}:null},[profile?.id,profile?.name]);
 async function save(){
  if(lock.current||!profile||name===profile.name)return;lock.current=true;setBusy(true);setError(null);setSaved(false);
  try{session.setProfile(await session.api.call<import('@/lib/api/contract').AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version:profile.version}));setSaved(true)}
  catch(e){
   const uncertain=e instanceof RequestError&&(e.outcomeUnknown||e.status===412)||e instanceof Error&&e.name==='AbortError';
   if(uncertain){
    try{const fresh=await session.api.call<AuthProfile>(`/v1/${realm}/profile`,{fresh:true});
     if(fresh.id!==profile.id){await session.ensure(true);return}
     session.setProfile(fresh);
     if(fresh.name===name){setSaved(true);setError(null)}
     else setError(new Error('نام ثبت‌شده در حساب «'+fresh.name+'» است. نام واردشده‌ات محفوظ است؛ آن را بررسی کن و دوباره ذخیره کن.'));
    }catch(readError){setError(readError instanceof Error?readError:new Error('نتیجهٔ ذخیره روشن نیست؛ حساب را دوباره بررسی کن.'))}
   }else if(e instanceof Error)setError(e);
  }finally{lock.current=false;setBusy(false)}
 }
 useEffect(()=>{if(error&&!busy)nameInput.current?.focus()},[error,busy]);
 useEffect(()=>{if(!saved)return;const timer=setTimeout(()=>setSaved(false),4000);return()=>clearTimeout(timer)},[saved]);
 async function logout(){
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);session.suspend();setName('');
  try{await session.api.logout();session.reset('anonymous');notifySession(realm);setBusy(false);lock.current=false;login()}
  catch(e){
   // Conceal the old identity until a fresh owned read settles logout uncertainty.
   await session.resume();const fresh=session.getSnapshot();
   if(fresh.status==='anonymous'){notifySession(realm);login()}
   else{setName(fresh.profile?.name??'');setError(e instanceof Error?e:new Error('خروج تأیید نشد. دوباره بررسی کن.'))}
   lock.current=false;setBusy(false)
  }
 }
 useLeaveGuard(status==='authenticated'&&!suspended&&name!==(profile?.name??''));
 const content=<div className="auth-panel">{realm==='provider'?<Link className="auth-text-button" href="/provider/profile/">بازگشت به پروفایل آرایشگاه</Link>:null}
  {status==='anonymous'&&realm==='customer'?<CustomerAuth onReady={()=>void session.ensure(true)}/>:null}
  {loading?<Skeleton label="در حال بررسی ورود…" variant="form"/>:null}
  <div className={error?"autosave-toast autosave-error":undefined}><RequestState error={error??sessionError} retry={()=>void load()}/></div>
  {profile&&status==='authenticated'&&!loading?<>
   {realm==='provider'?<AccountPlan key={profile.id} api={session.api}/>:null}
   {profile.test_mode?<p className="test-notice">محیط آزمایشی محلی — پیامک واقعی ارسال نشده است.</p>:null}
   {sessionError?<Button onClick={()=>void load()}>بررسی اتصال</Button>:null}
   <p>شمارهٔ تأییدشده: <bdi dir="ltr">{profile.phone}</bdi></p>
   <form onSubmit={e=>{e.preventDefault();void save()}}>
    <label>نام و نام خانوادگی<input ref={nameInput} onBlur={()=>void save()} autoComplete="name" maxLength={100} value={name} onChange={e=>{setName(e.target.value);setSaved(false)}} disabled={busy}/></label>

   </form>
   {saved?<p role="status" className="autosave-toast">نام ذخیره شد.</p>:null}
   <Button type="button" variant="outline" disabled={busy} onClick={()=>void logout()}>خروج از حساب</Button>
  </>:null}
 <AppearanceSettings/>
 <details className="install-help"><summary>افزودن وقتی به صفحهٔ اصلی گوشی</summary><p>در آیفون، از منوی اشتراک‌گذاری مرورگر «Add to Home Screen» را انتخاب کن. در اندروید، گزینهٔ نصب یا افزودن به صفحهٔ اصلی را در منوی مرورگر پیدا کن.</p><p>اگر این گزینه را نمی‌بینی، همچنان می‌توانی از وقتی در مرورگر استفاده کنی. برای دیدن و ثبت اطلاعات به اینترنت نیاز داری.</p></details></div>;
 return realm==='provider'?<ProviderGate title="حساب و تنظیمات" active="/provider/account/">{()=>content}</ProviderGate>:<CustomerShell title="حساب من">{content}</CustomerShell>;
}
