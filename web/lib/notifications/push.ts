import type { SessionAPI } from '@/components/auth/session-provider';
import type { NotificationDevice, NotificationDeviceList } from '@/lib/api/contract';
import {commandKey,RequestError,type Realm} from '../api/client';
import {csrf} from '../api/session-cookie';

export type PushAPI = Pick<SessionAPI, 'call'|'commandScope'>;
export type Device = NotificationDevice;
export type DeviceState = NotificationDeviceList;
export type DeviceOwner = Readonly<{scope:string; csrf:string}>;
export const deviceOwner=(api:PushAPI,realm:Realm):DeviceOwner=>({scope:api.commandScope(),csrf:csrf(realm)});
export const sameDeviceOwner=(a:DeviceOwner,b:DeviceOwner)=>a.scope===b.scope&&a.csrf===b.csrf;
export type DeviceContext = {
  api: PushAPI;
  realm: Realm;
  check: () => void;
  signal: AbortSignal;
};

// Taking an explicit realm and actor epoch before any async permission/SDK work
// avoids applying a delayed gesture to a replacement session using the same API.
export function deviceContext(api:PushAPI,realm:Realm,signal:AbortSignal,owner:DeviceOwner):DeviceContext {
  const check=()=>{
    // The render owner is captured before a gesture. A stable API object can
    // outlive its actor. The realm CSRF cookie is session-ID derived, so a
    // same-profile independent login is fenced even if the profile epoch stays
    // unchanged. This value stays in transient closure memory only.
    if(!owner.scope || !sameDeviceOwner(owner,deviceOwner(api,realm)) || signal.aborted || document.hidden)
      throw new DOMException('Session changed','AbortError');
  };
  check();
  return {api,realm,check,signal};
}
const devicePath=(realm:Realm)=>'/v1/'+realm+'/notification-devices';
export async function deviceState(ctx:DeviceContext) {
  ctx.check();
  const state=await ctx.api.call<DeviceState>(devicePath(ctx.realm),{fresh:true,signal:ctx.signal});
  ctx.check();
  return state;
}
export async function sendTestNotification(ctx:DeviceContext,intent:{current:string|null}) {
  ctx.check();
  if(ctx.realm!=='provider')throw new Error('آزمایش صندوق فقط در محیط آزمایشی ارائه‌دهنده در دسترس است.');
  intent.current??=commandKey();
  try{
    const result=await ctx.api.call<{devices:number}>('/v1/provider/notifications/test',{method:'POST',body:{},key:intent.current,signal:ctx.signal});
    ctx.check();intent.current=null;return result;
  }catch(error){if(!(error instanceof RequestError)||!error.outcomeUnknown)intent.current=null;throw error}
}
export const pushMode = process.env.NEXT_PUBLIC_PUSH_MODE ?? (process.env.NODE_ENV === 'development' ? 'mock' : 'off');
const config = {
  apiKey:process.env.NEXT_PUBLIC_FIREBASE_API_KEY,
  projectId:process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID,
  messagingSenderId:process.env.NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID,
  appId:process.env.NEXT_PUBLIC_FIREBASE_APP_ID,
};
const installationKey='barbers-notification-installation';
const validInstallation=(value:unknown):value is string=>typeof value==='string' && /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/.test(value);
export function storedInstallationID() {
  const value=localStorage.getItem(installationKey);
  return validInstallation(value)?value:null;
}
export function installationID() {
  const old=storedInstallationID();
  if(old)return old;
  const value=commandKey();
  localStorage.setItem(installationKey,value);
  if(storedInstallationID()!==value)throw new Error('ذخیرهٔ شناسهٔ این دستگاه ممکن نیست.');
  return value;
}
export function permissionState():NotificationPermission|'unsupported' {
  return typeof window!=='undefined' && window.isSecureContext && 'Notification'in window &&
    'PushManager'in window && 'serviceWorker'in navigator ? Notification.permission : 'unsupported';
}
export const firebaseConfigured=()=>Object.values(config).every(Boolean)&&Boolean(process.env.NEXT_PUBLIC_FIREBASE_VAPID_KEY);
export function registrationAvailable(state:DeviceState,transport:Device['transport']) {
  return transport==='mock' ? pushMode==='mock'&&state.mock_enabled===true :
    pushMode==='firebase'&&state.remote_enabled===true&&firebaseConfigured();
}
export async function worker(ctx?:DeviceContext) {
  ctx?.check();
  if(!window.isSecureContext || !('serviceWorker' in navigator))throw new Error('اعلان دستگاه به اتصال امن و مرورگر سازگار نیاز دارد.');
  let timer:ReturnType<typeof setTimeout>;
  const ready=(async()=>{
    // Reuse the same root registration as the static offline runtime.
    await navigator.serviceWorker.register('/sw.js',{updateViaCache:'none'});
    ctx?.check();
    return navigator.serviceWorker.ready;
  })();
  try{
    const registration=await Promise.race([ready,new Promise<never>((_,reject)=>{timer=setTimeout(()=>reject(new Error('راه‌اندازی اعلان دستگاه طول کشید. دوباره تلاش کنید.')),10000)})]);
    ctx?.check();
    return registration;
  }finally{clearTimeout(timer!)}
}
async function firebaseMessaging(ctx:DeviceContext) {
  const [{initializeApp,getApps},sdk]=await Promise.all([import('firebase/app'),import('firebase/messaging')]);
  ctx.check();
  if(!await sdk.isSupported())throw new Error('این مرورگر اعلان دستگاه را پشتیبانی نمی‌کند. در آیفون، برنامه را به صفحهٔ اصلی اضافه کنید.');
  ctx.check();
  const app=getApps().find(app=>app.name==='barbers-push')??initializeApp(config,'barbers-push');
  return {sdk,messaging:sdk.getMessaging(app)};
}
export async function enableDevice(ctx:DeviceContext,transport:Device['transport'],state:DeviceState,requestPermission=true) {
  ctx.check();
  if(!registrationAvailable(state,transport))throw new Error('ارسال اعلان دستگاه هنوز فعال نیست. اعلان‌های داخل برنامه در دسترس‌اند.');
  let token='';
  if(transport==='fcm'){
    const current=permissionState();
    if(current==='unsupported')throw new Error('این مرورگر اعلان دستگاه را پشتیبانی نمی‌کند. در آیفون، وقتی را به صفحهٔ اصلی اضافه کنید.');
    // Direct user gesture first, before loading the SDK or awaiting any fetch.
    const permission=requestPermission&&current==='default'?await Notification.requestPermission():current;
    ctx.check();
    if(permission!=='granted')throw new Error(permission==='denied'?'اجازهٔ اعلان بسته است. آن را در تنظیمات مرورگر فعال کنید.':'اجازهٔ اعلان داده نشد. اعلان‌های داخل برنامه همچنان در دسترس‌اند.');
    const {sdk,messaging}=await firebaseMessaging(ctx);
    const registration=await worker(ctx);
    ctx.check();
    // Firebase getToken itself prompts on default. Never call it in that state
    // (including renewal) or after the identity/permission changed.
    if(permissionState()!=='granted')throw new Error('اجازهٔ اعلان دستگاه تغییر کرد. دوباره وضعیت آن را بررسی کنید.');
    try{
      token=await sdk.getToken(messaging,{vapidKey:process.env.NEXT_PUBLIC_FIREBASE_VAPID_KEY,serviceWorkerRegistration:registration});
    }catch{throw new Error('ثبت اعلان دستگاه ممکن نشد. دوباره وضعیت را بررسی کنید.')}
    ctx.check();
    if(permissionState()!=='granted'||!token)throw new Error('ثبت دستگاه انجام نشد. دوباره تلاش کنید.');
  }
  ctx.check();
  const id=installationID();
  await ctx.api.call(devicePath(ctx.realm),{method:'POST',body:{installation_id:id,transport,token,permission:'granted'},signal:ctx.signal});
  ctx.check();
}
export async function disableDevice(ctx:DeviceContext) {
  ctx.check();
  const id=storedInstallationID();
  if(!id)throw new Error('شناسهٔ این دستگاه در دسترس نیست.');
  // Revoke only the authenticated own server binding. Firebase's deleteToken
  // removes the origin-level push subscription and may disrupt another binding
  // or a newer registration. It is not a realm-local disable operation.
  await ctx.api.call(devicePath(ctx.realm),{method:'DELETE',body:{installation_id:id},signal:ctx.signal});
  ctx.check();
}
export async function testOSNotification(ctx:DeviceContext) {
  ctx.check();
  if(!('Notification'in window))throw new Error('برای اعلان دستگاه در آیفون، برنامه را به صفحهٔ اصلی اضافه کنید.');
  if(await Notification.requestPermission()!=='granted')throw new Error('اجازهٔ اعلان دستگاه داده نشد؛ آزمایش داخل برنامه همچنان کار می‌کند.');
  ctx.check();
  const registration=await worker(ctx);
  ctx.check();
  await registration.showNotification('وقتی · اعلان آزمایشی',{body:'اعلان دستگاه آماده است. برای باز کردن برنامه لمس کنید.',icon:'/icon-192.png',tag:'barbers-device-test',data:{path:ctx.realm==='customer'?'/account/':'/'}});
  ctx.check();
}
