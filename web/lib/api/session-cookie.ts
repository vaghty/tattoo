import type { Realm } from './client';
import { advanceFence } from './session-fence.ts';
export function csrf(realm: Realm) {
  return document.cookie.split('; ').find(v=>v.startsWith(`${realm}_csrf=`))?.split('=')[1] ?? '';
}
export function notifySession(realm: Realm, options: {revalidate?:boolean} = {}) {
 advanceFence(realm);
 window.dispatchEvent(new CustomEvent('barbers-session',{detail:{realm,...options}}));
  if('BroadcastChannel' in window){const c=new BroadcastChannel('barbers-session');c.postMessage({realm,...options});c.close();}
}
