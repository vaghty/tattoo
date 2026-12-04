import { createClient, RequestError, type Realm, type Options } from './client';
import { advanceFence } from './session-fence';
import type { AuthProfile } from './contract';
export function csrf(realm: Realm) {
  return document.cookie.split('; ').find(v=>v.startsWith(`${realm}_csrf=`))?.split('=')[1] ?? '';
}
export function authClient(realm: Realm, onRotation?: () => void) {
  const client=createClient();
  async function rotate() {
    onRotation?.();
    if(!csrf(realm))throw new RequestError(401,{code:'auth.session_expired',message:'برای ادامه وارد شوید.',request_id:''});
    const run=async()=>{
      // Another tab may already have rotated while this tab waited for the lock.
      try{return (await client.request<AuthProfile>(`/v1/${realm}/profile`)).csrf_token;}
      catch(e){if(!(e instanceof RequestError)||e.status!==401)throw e;}
      const renewed=await client.request<AuthProfile>(`/v1/${realm}/auth/refresh`,{method:'POST',csrf:csrf(realm)});
      advanceFence(realm); window.dispatchEvent(new CustomEvent('vaghty-read-rotation',{detail:realm}));
      return renewed.csrf_token;
    };
    return navigator.locks ? navigator.locks.request(`barbers-auth-${realm}`,run) : run();
  }
  return { ...client, call:<T>(path:string,options:Options={})=>client.authenticated<T>(path,{...options,csrf:csrf(realm)},rotate), profile:()=>client.authenticated<AuthProfile>(`/v1/${realm}/profile`,{},rotate),
    save:(name:string,version:number)=>client.authenticated<AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version,csrf:csrf(realm)},rotate),
    logout:()=>client.request<void>(`/v1/${realm}/auth/logout`,{method:'POST',csrf:csrf(realm)}) };
}
export function notifySession(realm: Realm, options: {revalidate?:boolean} = {}) {
 advanceFence(realm);
 window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm,...options}}));
  if('BroadcastChannel' in window){const c=new BroadcastChannel('barbers-session');c.postMessage({realm,...options});c.close();}
}
