"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import "@/components/ui/setup-controls.css";
import { Skeleton } from '@/components/ui/skeleton';
import { ChevronLeft, CircleUserRound, ShieldCheck } from 'lucide-react';
import '@/components/provider/management-experience.css';
import './session-center.css';
import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { SessionLoading } from '@/components/ui/loading';
const ProviderGate = dynamic(() => import('@/components/provider/shell').then(m => m.ProviderGate), { ssr: false, loading: () => <SessionLoading/> });
const CustomerAuth = dynamic(() => import('@/components/booking/customer-auth').then(m => m.CustomerAuth), { ssr: false, loading: () => <Skeleton variant="form" label="در حال آماده‌سازی ورود…"/> });
const CustomerInbox = dynamic(() => import('@/components/provider/notification-center').then(m => m.NotificationCenter), { ssr: false });
// Account is already lazy-loaded by account.tsx. Keep this feature in that private lazy chunk instead of adding a second runtime chunk mapping.
import {SessionCenter} from './session-center';
const SavedBusinesses = dynamic(() => import('@/components/customer/saved-businesses').then(m => m.SavedBusinesses), { ssr: false, loading: () => <Skeleton label="در حال باز کردن ذخیره‌شده‌ها…"/> });
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { notifySession } from '@/lib/api/session-cookie';
import { RequestError, type Realm } from '@/lib/api/client';
import type { AuthProfile, ProviderSubscription } from '@/lib/api/contract';
import { useSession, type Session, type SessionAPI } from './session-provider';
import { OfflineReadPanel, useOfflineRead } from './offline-read-panel';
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
 return <section className="provider-account-plan" aria-label="طرح کسب‌وکار">
  <h2>{plan?.plan === 'pro' ? 'طرح پرو' : plan?.plan === 'basic' ? 'طرح پایهٔ رایگان' : 'اشتراک کسب‌وکار'}</h2>
  {plan?.plan === 'pro' && plan.pro_until ? <p>پایان دسترسی پرو: <time dateTime={plan.pro_until}>{new Intl.DateTimeFormat('fa-IR', {dateStyle:'long',timeStyle:'short',timeZone:'Asia/Tehran'}).format(new Date(plan.pro_until))}</time> به وقت تهران</p> : null}
  {failed ? <p>وضعیت طرح دریافت نشد.</p> : null}
  <Link href="/provider/subscription/" className="provider-account-quicklink">جزئیات اشتراک<ChevronLeft size={17} aria-hidden="true"/></Link>
 </section>;
}

function SavedBusinessDisclosure({ session, owner }: { session: Session; owner: string }) {
 const [open, setOpen] = useState(false);
 return <details onToggle={event => setOpen(event.currentTarget.open)}>
  <summary className="min-h-11 cursor-pointer py-2">کسب‌وکارهای ذخیره‌شده</summary>
  {open ? <SavedBusinesses session={session} owner={owner}/> : null}
 </details>;
}

function SessionCenterDisclosure({api,realm}:{api:SessionAPI;realm:Realm}) {
 const [opened,setOpened]=useState(false);
 return <details className="session-center-disclosure" onToggle={event=>{if(event.currentTarget.open)setOpened(true)}}>
  <summary className="min-h-11 cursor-pointer py-2 font-bold">دستگاه‌ها و نشست‌های فعال</summary>
  {opened?<SessionCenter api={api} realm={realm}/>:null}
 </details>;
}

export default function Account({realm}:{realm:Realm}) {
 const {session,profile,status,suspended,error:sessionError}=useSession(realm);
 const offline=useOfflineRead(session);
 const router=useRouter();const [name,setName]=useState('');
 const [busy,setBusy]=useState(false);const lock=useRef(false);const nameInput=useRef<HTMLInputElement>(null);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState(false);
 const path=realm==='provider'?'/provider/account/':'/account/';
 const loading=status==='unknown'||suspended;
 function login(){if(realm==='provider')router.replace(`/login/?next=${encodeURIComponent(path)}`)}
 async function load(){setError(null);await session.ensure(true)}
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{if(status==='anonymous'&&realm==='provider')router.replace(`/login/?realm=${realm}&next=${encodeURIComponent(path)}`)},[status,realm,path,router]);
 const draftKey=realm+':name:'+profile?.id+':'+profile?.version;
 const [base,setBase]=useState<{actor:string;key:string;name:string}|null>(null);
 const actor=realm+':'+profile?.id;
 const owned=base?.actor===actor;
 const conflict=owned&&base.key!==draftKey&&name!==profile?.name;
 useEffect(()=>{
  if(!profile){setBase(null);setName('');return}
  if(owned&&base.key===draftKey)return;
  if(owned&&name!==base.name&&name!==profile.name)return;
  if(owned)writeDraft(base.key);
  setBase({actor,key:draftKey,name:profile.name});
  setName(readDraft(draftKey,profile.name));
 },[actor,owned,base,profile,name,draftKey]);
 function chooseName(value:string){
  if(!profile||!base||!owned||lock.current)return;
  writeDraft(base.key);
  setBase({actor,key:draftKey,name:profile.name});
  setName(value);
  writeDraft(draftKey,value===profile.name?undefined:value);
  setError(null);setSaved(false);nameInput.current?.focus();
 }
 async function save(){
  if(!owned||conflict||lock.current||!profile||!name.trim()||name===profile.name)return;lock.current=true;setBusy(true);setError(null);setSaved(false);
  try{session.setProfile(await session.api.call<import('@/lib/api/contract').AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version:profile.version}));writeDraft(draftKey);setSaved(true)}
  catch(e){
   const uncertain=e instanceof RequestError&&(e.outcomeUnknown||e.status===412)||e instanceof Error&&e.name==='AbortError';
   if(uncertain){
    try{const fresh=await session.api.call<AuthProfile>(`/v1/${realm}/profile`,{fresh:true});
     if(fresh.id!==profile.id){await session.ensure(true);return}
     session.setProfile(fresh);
     if(fresh.name===name){writeDraft(draftKey);setSaved(true);setError(null)}
     else setError(fresh.version!==profile.version?null:new Error('نتیجهٔ ذخیره روشن نیست. نام ثبت‌شده را دوباره بررسی کن.'));
    }catch(readError){setError(readError instanceof Error?readError:new Error('نتیجهٔ ذخیره روشن نیست؛ حساب را دوباره بررسی کن.'))}
   }else if(e instanceof Error)setError(e);
  }finally{lock.current=false;setBusy(false)}
 }
 useEffect(()=>{if(error&&!busy)nameInput.current?.focus()},[error,busy]);
 useEffect(()=>{if(!saved)return;const timer=setTimeout(()=>setSaved(false),4000);return()=>clearTimeout(timer)},[saved]);
 async function logout(){
  if(lock.current)return;lock.current=true;setBusy(true);setError(null);writeDraft(draftKey);session.suspend();setName('');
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
 const isProvider = realm === 'provider';
 const identityFields = profile && owned ? <>
   <p>{isProvider?<ShieldCheck size={17} aria-hidden="true"/>:null}شمارهٔ تأییدشده: <bdi dir="ltr">{profile.phone}</bdi></p>
   <form onSubmit={e=>{e.preventDefault();void save()}}>
     <label>نام و نام خانوادگی<input ref={nameInput} autoComplete="name" maxLength={100} value={name} onChange={e=>{writeDraft(draftKey,e.target.value===profile.name?undefined:e.target.value);setName(e.target.value);setSaved(false)}} readOnly={conflict} disabled={busy}/></label>
     {conflict?<div className="conflict-panel">
      <p role="alert">نام ثبت‌شده تغییر کرده است. نام فعلی حساب — <bdi>{profile.name}</bdi></p>
      <button type="button" className="auth-text-button" disabled={busy} onClick={()=>chooseName(name)}>ادامه با نام پیشنهادی</button>
     </div>:null}
     {name!==profile.name&&!busy?<button type="button" className="auth-text-button" onClick={()=>chooseName(profile.name)}>بازگرداندن نام ثبت‌شده</button>:null}
     <button type="submit" disabled={conflict||busy||!name.trim()||name===profile.name}>ذخیره نام</button>
   </form>
   {saved?<p role="status" className="autosave-toast">نام ذخیره شد.</p>:null}
 </> : null;
 const content=<div className={isProvider?"auth-panel provider-account-settings":"auth-panel"}>
  {isProvider?<Link className="auth-text-button provider-account-quicklink" href="/provider/profile/">بازگشت به پروفایل آرایشگاه<ChevronLeft size={17} aria-hidden="true"/></Link>:null}
  {status==='anonymous'&&!isProvider?<CustomerAuth onReady={()=>void session.ensure(true)}/>:null}
  {loading?<Skeleton label="در حال بررسی ورود…" variant="form"/>:null}
  <div className={error?"autosave-toast autosave-error":undefined}><RequestState error={error??sessionError} retry={()=>void load()}/></div>
  {profile&&status==='authenticated'&&!loading?<>
   {profile.test_mode?<p className="test-notice">محیط آزمایشی محلی: پیامک واقعی ارسال نشده است.</p>:null}
   {sessionError?<Button onClick={()=>void load()}>بررسی اتصال</Button>:null}
   {isProvider?<><section className="provider-account-identity" aria-label="اطلاعات خصوصی حساب">
    <h2><CircleUserRound size={20} aria-hidden="true"/>اطلاعات حساب</h2>{identityFields}
   </section><AccountPlan key={profile.id} api={session.api}/></>:identityFields}
   <SessionCenterDisclosure key={"sessions:"+profile.id} api={session.api} realm={realm}/>
   {!isProvider?<SavedBusinessDisclosure key={"saved:"+profile.id} session={session} owner={profile.id}/>:null}
   {!isProvider?<Link href="/booking/?request=list">درخواست‌های نوبت من</Link>:null}
   {!isProvider?<Button type="button" variant="outline" disabled={busy} onClick={()=>void logout()}>خروج از حساب</Button>:null}
  </>:null}
  <AppearanceSettings/>
  <details className="install-help"><summary>افزودن وقتی به صفحهٔ اصلی گوشی</summary><p>در آیفون، از منوی اشتراک‌گذاری مرورگر «Add to Home Screen» را انتخاب کن. در اندروید، گزینهٔ نصب یا افزودن به صفحهٔ اصلی را در منوی مرورگر پیدا کن.</p><p>اگر این گزینه را نمی‌بینی، همچنان می‌توانی از وقتی در مرورگر استفاده کنی. آخرین اطلاعات قابل نمایش با زمان دریافت مشخص است؛ اطلاعات خصوصی و ثبت تغییرات به اتصال نیاز دارند.</p></details>
  {isProvider&&profile&&status==='authenticated'&&!loading?<div className="provider-account-session"><Button type="button" variant="outline" disabled={busy} onClick={()=>void logout()}>خروج از حساب</Button></div>:null}
 </div>;

 return realm==='provider'?<ProviderGate title="حساب و تنظیمات" active="/provider/account/">{()=>content}</ProviderGate>:<CustomerShell title="حساب من" headerActions={profile && status === 'authenticated' && !suspended && !offline.unavailable ?
   <CustomerInbox key={profile.id} realm="customer" api={session.api}/> : null}>{offline.unavailable&&status!=='anonymous'?<OfflineReadPanel page="/account/" realm="customer" values={offline.values} retry={()=>void session.resume()}/>:content}</CustomerShell>;
}
