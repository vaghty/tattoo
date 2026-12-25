"use client";
import {useEffect,useRef,useState} from 'react';
import {BellRing,Smartphone} from 'lucide-react';
import {deviceContext,deviceOwner,sameDeviceOwner,deviceState,disableDevice,enableDevice,firebaseConfigured,storedInstallationID,permissionState,pushMode,registrationAvailable,sendTestNotification,testOSNotification,type DeviceContext,type DeviceOwner,type DeviceState,type PushAPI} from '@/lib/notifications/push';
import {RequestError,type Realm} from '@/lib/api/client';

export function PushSettings({api,realm}:{api:PushAPI;realm:Realm}) {
  const [loadedState,setState]=useState<{owner:DeviceOwner;realm:Realm;value:DeviceState}|null>(null);
  const [installation,setInstallation]=useState<string|null>(null);
  const [permission,setPermission]=useState(permissionState);
  const [busy,setBusy]=useState(false);
  const [uncertain,setUncertain]=useState(false);
  const busyRef=useRef(false);
  const testIntent=useRef<string|null>(null);
  const lifetime=useRef<{controller:AbortController;owner:DeviceOwner;realm:Realm}|null>(null);
  const [message,setMessage]=useState('');
  const [error,setError]=useState('');
  const owner=deviceOwner(api,realm);
  const ownsLifetime=()=>lifetime.current?.realm===realm&&sameDeviceOwner(lifetime.current.owner,owner)&&sameDeviceOwner(owner,deviceOwner(api,realm));
  const currentLifetime=ownsLifetime();
  const state=currentLifetime&&loadedState?.realm===realm&&sameDeviceOwner(loadedState.owner,owner)?loadedState.value:null;
  async function load(ctx:DeviceContext){
    const value=await deviceState(ctx);
    ctx.check();const id=storedInstallationID();
    setInstallation(id);setState({owner,realm,value});setPermission(permissionState());setUncertain(false);
    return value;
  }
  const eligible=(ctx:DeviceContext)=>{try{ctx.check();return true}catch{return false}};
  const sameLifetime=(ctx:DeviceContext)=>lifetime.current?.controller.signal===ctx.signal&&!ctx.signal.aborted&&ownsLifetime();
  useEffect(()=>{
    const controller=new AbortController();lifetime.current={controller,owner,realm};busyRef.current=false;
    setState(null);setInstallation(null);setBusy(false);setUncertain(false);setMessage('');setError('');testIntent.current=null;
    let ctx:DeviceContext;
    try{ctx=deviceContext(api,realm,controller.signal,owner)}catch{return()=>controller.abort()}
    // Settings were opened explicitly. Refresh an existing opt-in only if
    // server capability remains enabled, browser permission is still granted,
    // and the same session owns this registration. Never prompt on renewal.
    busyRef.current=true;setBusy(true);
    void load(ctx).then(async value=>{
      const existing=value.devices.find(d=>d.installation_id===storedInstallationID());
      if(existing?.transport==='fcm'&&registrationAvailable(value,'fcm')&&permissionState()==='granted'){
        await enableDevice(ctx,'fcm',value,false);await load(ctx);
      }
    }).catch(()=>{if(eligible(ctx))setError('وضعیت اعلان دستگاه دریافت نشد. دوباره بررسی کنید.')})
    .finally(()=>{if(sameLifetime(ctx)){busyRef.current=false;setBusy(false)}});
    const visible=()=>{if(eligible(ctx))setPermission(permissionState())};
    document.addEventListener('visibilitychange',visible);window.addEventListener('focus',visible);
    return()=>{controller.abort();document.removeEventListener('visibilitychange',visible);window.removeEventListener('focus',visible)};
  },[api,realm,owner.scope,owner.csrf]);
  async function run(action:(ctx:DeviceContext)=>Promise<void>,mutation=false){
    if(busyRef.current||!lifetime.current||!ownsLifetime())return;
    let ctx:DeviceContext;
    try{ctx=deviceContext(api,realm,lifetime.current.controller.signal,owner)}catch{return}
    busyRef.current=true;setBusy(true);setMessage('');setError('');
    if(mutation)setUncertain(true);
    try{await action(ctx)}
    catch(e){
      if(!eligible(ctx))return;
      setPermission(permissionState());
      if(e instanceof RequestError&&e.code==='notification.binding_conflict'){
        setError('اعلان این مرورگر قبلاً به نشست دیگری متصل است. ابتدا اتصال قبلی را در همان نشست قطع کنید یا از آن نشست خارج شوید.');
      }else if(mutation&&e instanceof RequestError&&e.outcomeUnknown){
        setUncertain(true);setError('نتیجهٔ درخواست مشخص نیست. پیش از تلاش دوباره وضعیت دستگاه را بررسی کنید.');
      }else if(e instanceof RequestError){setError('درخواست انجام نشد. وضعیت دستگاه را دوباره بررسی کنید.')}
      else setError(e instanceof Error&&e.name!=='FirebaseError'&&e.name!=='AbortError'?e.message:'درخواست انجام نشد. دوباره تلاش کنید.');
    }finally{if(sameLifetime(ctx)){busyRef.current=false;setBusy(false)}}
  }
  const device=state?.devices.find(d=>d.installation_id===installation)??null;
  const mock=state?.mock_enabled===true;
  const remote=state?.remote_enabled===true;
  const transport=pushMode==='firebase'?'fcm':'mock';
  const available=!!state&&registrationAvailable(state,transport);
  const canPrompt=permission!=='unsupported'&&permission!=='denied';
  const description=!state?'وضعیت دستگاه را بررسی کنید.':
    device?.transport==='mock'?'آزمایش اعلان برای این دستگاه فعال است. این آزمایش ارسال واقعی نیست.':
    device?.transport==='fcm'?!remote||pushMode!=='firebase'?'این دستگاه ثبت شده است، اما ارسال واقعی در این نسخه فعال نیست.':
      permission!=='granted'?'این دستگاه ثبت شده است، ولی اجازهٔ اعلان مرورگر فعال نیست.':'این دستگاه برای ارسال اعلان ثبت شده است. دریافت روی دستگاه هنوز تأیید نشده است.':
    available?transport==='mock'?'نسخهٔ آزمایشی: اعلان داخل برنامه را روی دستگاه‌های متصل امتحان کنید.':
      permission==='unsupported'?'اعلان دستگاه در این مرورگر پشتیبانی نمی‌شود. در آیفون، وقتی را به صفحهٔ اصلی اضافه کنید.':
      permission==='denied'?'اجازهٔ اعلان بسته است. آن را در تنظیمات مرورگر فعال کنید.':'با اجازهٔ شما، این دستگاه برای دریافت اعلان ثبت می‌شود.':
    pushMode==='firebase'&&!firebaseConfigured()?'تنظیمات اعلان دستگاه هنوز آماده نیست. اعلان‌های داخل برنامه در دسترس‌اند.':
    'اعلان‌های داخل برنامه فعال‌اند؛ ارسال به دستگاه در این نسخه فعال نیست.';
  return <section className="push-settings" aria-labelledby="push-settings-title">
    <div className="push-settings-heading"><Smartphone size={18}/><h3 id="push-settings-title">اعلان این دستگاه</h3></div>
    <p>{description} ثبت یا غیرفعال‌کردن اعلان، شما را از حساب خارج نمی‌کند.</p>
    {pushMode==='firebase'?<p>اعلان این مرورگر فقط به یک نشست متصل می‌شود. نشست‌های دیگر را در دستگاه‌های جداگانه ثبت کنید.</p>:null}
    <div className="push-settings-actions">
      {!state||uncertain?<button type="button" disabled={busy} onClick={()=>void run(async ctx=>{await load(ctx)})}>بررسی وضعیت دستگاه</button>:
        device?<button type="button" disabled={busy} onClick={()=>void run(async ctx=>{await disableDevice(ctx);const current=await load(ctx);ctx.check();if(current.devices.some(d=>d.installation_id===storedInstallationID())){setUncertain(true);setError('غیرفعال شدن اعلان این دستگاه تأیید نشد. وضعیت را دوباره بررسی کنید.');return}setMessage('اعلان این دستگاه غیرفعال شد. صندوق اعلان‌ها همچنان در دسترس است.')},true)}>غیرفعال کردن این دستگاه</button>:
        available&&(transport==='mock'||canPrompt)?<button type="button" disabled={busy} onClick={()=>void run(async ctx=>{await enableDevice(ctx,transport,state);const current=await load(ctx);ctx.check();if(!current.devices.some(d=>d.installation_id===storedInstallationID()&&d.transport===transport)){setUncertain(true);setError('ثبت اعلان این دستگاه تأیید نشد. وضعیت را دوباره بررسی کنید.');return}setMessage('این دستگاه ثبت شد.')},true)}>فعال کردن {transport==='mock'?'آزمایش اعلان':'اعلان دستگاه'}</button>:null}
      {state&&!uncertain&&mock&&realm==='provider'?<button type="button" disabled={busy} onClick={()=>void run(async ctx=>{const result=await sendTestNotification(ctx,testIntent);ctx.check();window.dispatchEvent(new Event('barbers-notifications-refresh'));setMessage(`اعلان آزمایشی به صندوق اعلان‌ها رسید؛ ${result.devices.toLocaleString('fa-IR')} دستگاه ثبت‌شده.`)})}><BellRing size={16}/> آزمایش اعلان داخل برنامه</button>:null}
      {device?.transport==='mock'&&mock&&!uncertain?<button type="button" disabled={busy} onClick={()=>void run(async ctx=>{await testOSNotification(ctx);ctx.check();setMessage('درخواست نمایش اعلان آزمایشی در این دستگاه انجام شد.')})}>آزمایش اعلان دستگاه</button>:null}
    </div>
    {currentLifetime&&busy?<p role="status">در حال انجام…</p>:null}{currentLifetime&&message?<p role="status">{message}</p>:null}{currentLifetime&&error?<p role="alert">{error}</p>:null}
  </section>;
}
