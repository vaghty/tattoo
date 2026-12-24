import { createClient, changedSession, type Realm, type Options } from './client.ts';
import type { AuthProfile } from './contract';
import { csrf } from './session-cookie.ts';
export { csrf, notifySession } from './session-cookie.ts';
export function authClient(realm: Realm, onRotation?: () => void) {
  const client=createClient();
  let binding:{scope:string;csrf:string;cookie:string}|null=null, generation=0;
  const cookie=()=>csrf(realm);
  const current=()=>!binding||binding.cookie===cookie();
  function proof(profile:AuthProfile) {
    if(!profile||profile.realm!==realm||typeof profile.id!=='string'||!profile.id||!Array.isArray(profile.memberships)||typeof profile.csrf_token!=='string'||!profile.csrf_token)throw changedSession();
    const seen=cookie();
    if(seen&&seen!==profile.csrf_token)throw changedSession();
    return {scope:JSON.stringify([profile.id,profile.memberships]),csrf:profile.csrf_token,cookie:seen};
  }
  function bind(profile:AuthProfile) {
    const next=proof(profile);
    if(binding&&binding.scope!==next.scope){generation++;client.dispose();}
    binding=next;
  }
  function dispose() { generation++;binding=null;client.dispose(); }
  async function call<T>(path:string,options:Options={}) {
    const seen=cookie(),original=binding?.csrf??seen, expected=binding?.scope, own=generation;
    const read=(options.method??'GET')==='GET', profile=read&&path===`/v1/${realm}/profile`;
    if(!profile&&!current())throw changedSession();
    const result=await client.authenticated<T>(path,{...options,csrf:original},async()=>{
      onRotation?.();
      const {rotateSession}=await import('./auth-rotation.ts');
      return rotateSession(realm,original,client,()=>own===generation&&binding?.scope===expected,(p)=>{
        const next=proof(p);
        if(expected&&expected!==next.scope)throw changedSession();
        binding=next;
        return next.csrf;
      });
    });
    if(!profile&&(own!==generation||!current()||!binding&&cookie()!==seen)){
      if(!read)throw new DOMException('Session changed','AbortError');
      throw changedSession();
    }
    return result;
  }
  return { ...client, bind, current, dispose, call, profile:()=>call<AuthProfile>(`/v1/${realm}/profile`),
    save:(name:string,version:number)=>call<AuthProfile>(`/v1/${realm}/profile`,{method:'PATCH',body:{name},version}),
    logout:()=>client.request<void>(`/v1/${realm}/auth/logout`,{method:'POST',csrf:binding?.csrf??cookie()}) };
}
