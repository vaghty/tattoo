import type { Realm } from './client';
import { getPublicSite } from '../site-context.ts';
import type { DeviceBoundary } from './offline-views';
const prefix='vaghty-session-event:';
export const realmFromFence=(k:string|null):Realm|null=>k===prefix+'provider'?'provider':k===prefix+'customer'?'customer':null;
export function advanceFence(realm:Realm){try{window.localStorage.setItem(prefix+realm,crypto.randomUUID())}catch{/* optional */}}
export function deviceBoundary(realm:Realm):DeviceBoundary{
 if(typeof window==='undefined')return null;
 try{const store=window.localStorage,k=prefix+realm;let fence=store.getItem(k);
  if(!fence){fence=crypto.randomUUID();store.setItem(k,fence);if(store.getItem(k)!==fence)return null}
  const site=getPublicSite();if(site?.tenant&&(!site.business_id||site.request_origin!==location.origin))return null;
  return {origin:location.origin,tenant:site?.tenant?site.business_id!:'',fence};
 }catch{return null}
}
