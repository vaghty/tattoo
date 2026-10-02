"use client";
import {useEffect,useRef,useState} from 'react';
import {BellRing,Smartphone} from 'lucide-react';
import {disableDevice,enableDevice,installationID,pushMode,sendTestNotification,testOSNotification,type Device,type DeviceState,type PushAPI} from '@/lib/notifications/push';

export function PushSettings({api}:{api:PushAPI}) {
  const [device,setDevice]=useState<Device|null>(null);
  const [loaded,setLoaded]=useState(false);
  const [mock,setMock]=useState(false);
  const [busy,setBusy]=useState(false);
  const busyRef=useRef(false);
  const testIntent=useRef<string|null>(null);
  const [message,setMessage]=useState('');
  const [error,setError]=useState('');
  async function load(){const state=await api.call<DeviceState>('/v1/provider/notification-devices');setDevice(state.devices.find(d=>d.installation_id===installationID())??null);setMock(state.mock_enabled);setLoaded(true)}
  useEffect(()=>{let active=true;void api.call<DeviceState>('/v1/provider/notification-devices').then(async state=>{if(!active)return;const existing=state.devices.find(d=>d.installation_id===installationID())??null;setDevice(existing);setMock(state.mock_enabled);setLoaded(true);if(existing?.transport==='fcm'&&pushMode==='firebase'&&'Notification'in window&&Notification.permission==='granted')await enableDevice(api,'fcm',false)}).catch(()=>{if(active)setError('وضعیت اعلان دستگاه دریافت نشد. دوباره بررسی کنید.')});return()=>{active=false}},[api]);
  async function run(action:()=>Promise<void>){if(busyRef.current)return;busyRef.current=true;setBusy(true);setMessage('');setError('');try{await action()}catch(e){setError(e instanceof Error?e.message:'درخواست انجام نشد. دوباره تلاش کنید.')}finally{busyRef.current=false;setBusy(false)}}
  const transport=pushMode==='firebase'?'fcm':'mock';
  const available=pushMode==='firebase'||(pushMode==='mock'&&mock);
  return <section className="push-settings" aria-labelledby="push-settings-title">
    <div className="push-settings-heading"><Smartphone size={18}/><h3 id="push-settings-title">اعلان این دستگاه</h3></div>
    <p>{device?device.transport==='mock'?'آزمایش اعلان برای این دستگاه فعال است. ارسال بیرون از برنامه هنوز فعال نیست.':'این دستگاه ثبت شده است. ارسال واقعی Firebase در این نسخه هنوز فعال نیست.':available?transport==='mock'?'نسخهٔ آزمایشی: اعلان داخل برنامه را روی همهٔ دستگاه‌های متصل امتحان کنید.':'با اجازهٔ شما، این دستگاه برای دریافت اعلان ثبت می‌شود.':'اعلان‌های داخل برنامه فعال‌اند؛ ارسال به دستگاه در این نسخه فعال نیست.'}</p>
    <div className="push-settings-actions">
      {!loaded?<button type="button" disabled={busy} onClick={()=>void run(load)}>بررسی وضعیت دستگاه</button>:device?<button type="button" disabled={busy} onClick={()=>void run(async()=>{await disableDevice(api,device.transport);setDevice(null);setMessage('اعلان این دستگاه غیرفعال شد. صندوق اعلان‌ها همچنان در دسترس است.')})}>غیرفعال کردن این دستگاه</button>:available?<button type="button" disabled={busy} onClick={()=>void run(async()=>{await enableDevice(api,transport);await load();setMessage('این دستگاه ثبت شد.')})}>فعال کردن {transport==='mock'?'آزمایش اعلان':'اعلان دستگاه'}</button>:null}
      {loaded&&mock?<button type="button" disabled={busy} onClick={()=>void run(async()=>{const result=await sendTestNotification(api,testIntent);window.dispatchEvent(new Event('barbers-notifications-refresh'));setMessage(`اعلان آزمایشی به صندوق اعلان‌ها رسید؛ ${result.devices.toLocaleString('fa-IR')} دستگاه ثبت‌شده.`)})}><BellRing size={16}/> آزمایش اعلان داخل برنامه</button>:null}
      {device?.transport==='mock'?<button type="button" disabled={busy} onClick={()=>void run(async()=>{await testOSNotification();setMessage('اعلان آزمایشی این دستگاه نمایش داده شد.')})}>آزمایش اعلان دستگاه</button>:null}
    </div>
    {busy?<p role="status">در حال انجام…</p>:null}{message?<p role="status">{message}</p>:null}{error?<p role="alert">{error}</p>:null}
  </section>;
}
