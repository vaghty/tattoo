import { createClient, RequestError, type Realm, type Options } from './client';
import type { AuthProfile } from './contract';
export function csrf(realm: Realm) {
  return document.cookie.split('; ').find(v=>v.startsWith(`${realm}_csrf=`))?.split('=')[1] ?? '';
}
export function authClient(realm: Realm) {
  const client=createClient();
  async function rotate() {
    if(!csrf(realm))throw new RequestError(401,{code:'auth.session_expired',message:'برای ادامه وارد شوید.',request_id:''});
    const run=async()=>{
      // Another tab may already have rotated while this tab waited for the lock.
      try{return (await client.request<AuthProfile>(`/v1/${realm}/profile`)).csrf_token;}
      catch(e){if(!(e instanceof RequestError)||e.status!==401)throw e;}
      return (await client.request<AuthProfile>(`/v1/${realm}/auth/refresh`,{method:'POST',csrf:csrf(realm)})).csrf_token;
    };
    return navigator.locks ? navigator.locks.request(`barbers-auth-${realm}`,run) : run();
  }
  return { ...client, call:<T>(path:string,options:Options={})=>client.authenticated<T>(path,{...options,csrf:csrf(realm)},rotate), profile:()=>client.authenticated<AuthProfile>(`/v1/${realm}/profile`,{},rotate),
    save:(name:string,version:number)=>client.authenticated<AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version,csrf:csrf(realm)},rotate),
    logout:()=>client.request<void>(`/v1/${realm}/auth/logout`,{method:'POST',csrf:csrf(realm)}) };
}
export function notifySession(realm: Realm) {
 window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm}}));
  if('BroadcastChannel' in window){const c=new BroadcastChannel('barbers-session');c.postMessage({realm});c.close();}
}
export function safeNext(value:string|null,realm:Realm) {
  const fallback=realm==='provider'?'/':'/account/';
  if(!value||!value.startsWith('/')||value.startsWith('//')||value.includes('\\'))return fallback;
  const url=new URL(value,window.location.origin);
  const allowed=realm==='provider'?['/','/provider/','/provider/setup/','/provider/calendar/','/provider/services/','/provider/hours/','/provider/clients/','/provider/account/','/provider/profile/','/provider/money/','/provider/campaigns/']:['/account/'];
  return url.origin===window.location.origin&&allowed.includes(url.pathname)?url.pathname:fallback;
}
