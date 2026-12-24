import type { authClient } from '@/lib/api/auth';
import {commandKey,RequestError} from '../api/client';

export type PushAPI = Pick<ReturnType<typeof authClient>, 'call'>;
export type Device = {installation_id:string;transport:'mock'|'fcm';permission:'granted'};
export type DeviceState = {mock_enabled:boolean;devices:Device[]};
export async function sendTestNotification(api:PushAPI,intent:{current:string|null}) {
  intent.current??=commandKey();
  try{const result=await api.call<{devices:number}>('/v1/provider/notifications/test',{method:'POST',body:{},key:intent.current});intent.current=null;return result}
  catch(error){if(!(error instanceof RequestError)||!error.outcomeUnknown)intent.current=null;throw error}
}
export const pushMode = process.env.NEXT_PUBLIC_PUSH_MODE ?? (process.env.NODE_ENV === 'development' ? 'mock' : 'off');
const config = {
  apiKey:process.env.NEXT_PUBLIC_FIREBASE_API_KEY,
  projectId:process.env.NEXT_PUBLIC_FIREBASE_PROJECT_ID,
  messagingSenderId:process.env.NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID,
  appId:process.env.NEXT_PUBLIC_FIREBASE_APP_ID,
};
export function installationID() {
  const key='barbers-notification-installation';
  let value=localStorage.getItem(key);
  if(!value || !/^[0-9a-f-]{36}$/.test(value)){value=commandKey();localStorage.setItem(key,value)}
  return value;
}
export async function worker() {
  if(!window.isSecureContext || !('serviceWorker' in navigator))throw new Error('اعلان دستگاه به اتصال امن و مرورگر سازگار نیاز دارد.');
  await navigator.serviceWorker.register('/sw.js');
  let timer:ReturnType<typeof setTimeout>;
  try{return await Promise.race([navigator.serviceWorker.ready,new Promise<never>((_,reject)=>{timer=setTimeout(()=>reject(new Error('راه‌اندازی اعلان دستگاه طول کشید. دوباره تلاش کنید.')),10000)})])}
  finally{clearTimeout(timer!)}
}
function assertFirebaseConfig(){if(!Object.values(config).every(Boolean)||!process.env.NEXT_PUBLIC_FIREBASE_VAPID_KEY)throw new Error('تنظیمات اعلان دستگاه هنوز آماده نیست. اعلان‌های داخل برنامه فعال‌اند.')}
async function firebaseMessaging() {
  assertFirebaseConfig();
  const [{initializeApp,getApps},sdk]=await Promise.all([import('firebase/app'),import('firebase/messaging')]);
  if(!await sdk.isSupported())throw new Error('این مرورگر اعلان دستگاه را پشتیبانی نمی‌کند. در آیفون، برنامه را به صفحهٔ اصلی اضافه کنید.');
  const app=getApps().find(app=>app.name==='barbers-push')??initializeApp(config,'barbers-push');
  return {sdk,messaging:sdk.getMessaging(app)};
}
export async function enableDevice(api:PushAPI,transport:'mock'|'fcm',requestPermission=true) {
  let token='';
  if(transport==='fcm'){
    assertFirebaseConfig();
    if(!('Notification'in window))throw new Error('در آیفون، برنامه را به صفحهٔ اصلی اضافه و از همان‌جا باز کنید.');
    const permission=requestPermission?await Notification.requestPermission():Notification.permission;
    if(permission!=='granted')throw new Error(permission==='denied'?'اجازهٔ اعلان بسته است. آن را در تنظیمات مرورگر فعال کنید.':'اجازهٔ اعلان داده نشد. اعلان‌های داخل برنامه همچنان در دسترس‌اند.');
    const {sdk,messaging}=await firebaseMessaging();
    token=await sdk.getToken(messaging,{vapidKey:process.env.NEXT_PUBLIC_FIREBASE_VAPID_KEY,serviceWorkerRegistration:await worker()});
    if(!token)throw new Error('ثبت دستگاه انجام نشد. دوباره تلاش کنید.');
  }
  await api.call('/v1/provider/notification-devices',{method:'POST',body:{installation_id:installationID(),transport,token,permission:'granted'}});
}
export async function disableDevice(api:PushAPI,transport:'mock'|'fcm') {
  // Revoke delivery at the authenticated server first, even if the SDK is offline.
  await api.call('/v1/provider/notification-devices',{method:'DELETE',body:{installation_id:installationID()}});
  if(transport==='fcm'){
    try{const {sdk,messaging}=await firebaseMessaging();await sdk.deleteToken(messaging)}catch{/* Server registration is already revoked. */}
  }
}
export async function testOSNotification() {
  if(!('Notification'in window))throw new Error('برای اعلان دستگاه در آیفون، برنامه را به صفحهٔ اصلی اضافه کنید.');
  if(await Notification.requestPermission()!=='granted')throw new Error('اجازهٔ اعلان دستگاه داده نشد؛ آزمایش داخل برنامه همچنان کار می‌کند.');
  const registration=await worker();
  await registration.showNotification('وقتی · اعلان آزمایشی',{body:'اعلان دستگاه آماده است. برای باز کردن دفتر لمس کنید.',icon:'/icon-192.png',tag:'barbers-device-test',data:{path:'/'}});
}
