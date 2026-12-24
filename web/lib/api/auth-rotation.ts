import { csrf } from './session-cookie.ts';
import { advanceFence } from './session-fence.ts';
import { changedSession, RequestError, type createClient, type Realm } from './client.ts';
import type { AuthProfile } from './contract';

// Only load renewal on a rejected session, never defer an initial command.
export async function rotateSession(realm:Realm,original:string,client:ReturnType<typeof createClient>,current:()=>boolean,accept:(profile:AuthProfile)=>string) {
  if(!original)throw new RequestError(401,{code:'auth.session_expired',message:'برای ادامه وارد شوید.',request_id:''});
  const unchanged=()=>{if(!current()||csrf(realm)!==original)throw changedSession();};
  const run=async()=>{
    unchanged();
    let existing:AuthProfile|undefined;
    try{existing=await client.request<AuthProfile>(`/v1/${realm}/profile`);}
    catch(e){if(!(e instanceof RequestError)||e.status!==401)throw e;}
    unchanged();
    if(existing){
      if(existing.csrf_token!==original)throw changedSession();
      return accept(existing);
    }
    const renewed=await client.request<AuthProfile>(`/v1/${realm}/auth/refresh`,{method:'POST',csrf:original});
    if(!current()||csrf(realm)!==renewed?.csrf_token)throw changedSession();
    const next=accept(renewed);
    advanceFence(realm); window.dispatchEvent(new CustomEvent('vaghty-read-rotation',{detail:realm}));
    return next;
  };
  return navigator.locks ? navigator.locks.request(`barbers-auth-${realm}`,run) : run();
}
