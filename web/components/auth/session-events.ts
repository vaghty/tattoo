import { siteOnline, reachabilityEvent } from '@/lib/browser-request';
import { realmFromFence } from '@/lib/api/session-fence';
import { createRefreshGate } from '@/lib/api/visible-refresh';
import type { Realm } from '@/lib/api/client';
import type { Session } from './session-provider';
export function attachEvents(sessions: Record<Realm, Session>) {
    const gate=createRefreshGate(async forced=>{await Promise.all(Object.values(sessions).map(s=>s.refreshSeen(forced)))},()=>!document.hidden&&siteOnline());
    const periodic=setInterval(()=>gate.schedule(),75_000),hinted=()=>gate.schedule(true);
    const offline=()=>{for(const s of Object.values(sessions))s.views.setUnreachable(true)};
    const storage=(e:StorageEvent)=>{
      if(e.key===null){for(const s of Object.values(sessions))s.views.clear();return}
      const realm=realmFromFence(e.key);if(!realm)return;const s=sessions[realm];
      if(!('BroadcastChannel' in window)){const active=s.active();s.reset();if(active)void s.ensure(true)}
      else if(!s.views.readable())s.views.clear();
    };
    const rotated=(e:Event)=>{const r=(e as CustomEvent<Realm>).detail;if(r==='customer'||r==='provider')sessions[r].views.clear()};
    const visibility = () => {
      document.body.toggleAttribute('data-private-hidden', document.hidden);
      for (const session of Object.values(sessions)) {
        if (!session.active()) continue;
        if (document.hidden) session.suspend();
        else void session.resume();
      }
    };
    // A cached document can return without a matching visibilitychange.
    const freeze = (event: PageTransitionEvent) => {
      if (!event.persisted) return;
      document.body.setAttribute('data-private-hidden', '');
      for (const session of Object.values(sessions)) if (session.active()) session.suspend();
    };
    const restore = (event: PageTransitionEvent) => {
      if (event.persisted) visibility();
    };
    const focus = () => { gate.schedule(); if (!document.hidden) for (const session of Object.values(sessions)) if (session.active()) void session.ensure(); };
    const online = () => { gate.schedule(true); if (!document.hidden) for (const session of Object.values(sessions)) if (session.active()) void session.resume(); };
    const changed = (event: Event | MessageEvent) => {
      const detail = event instanceof MessageEvent ? event.data : (event as CustomEvent<{realm?:Realm;revalidate?:boolean}>).detail;
      const realm = detail?.realm;
      const realms: Realm[] = realm === 'provider' || realm === 'customer' ? [realm] : ['provider', 'customer'];
      for (const key of realms) {
        const session = sessions[key], active = session.active();
        if (detail?.revalidate) {
          // Same-account OTP renewal preserves drafts while private content is
          // hidden. ensure still resets everything if identity/membership changes.
          session.views.clear(); session.suspend();session.api.invalidate();
        } else session.reset();
        if (active) void session.ensure(true);
      }
    };
    const revalidate = () => { sessions.provider.suspend(); sessions.provider.api.invalidate(); void sessions.provider.ensure(true); };
    const channel = 'BroadcastChannel' in window ? new BroadcastChannel('barbers-session') : null;
    if (channel) channel.onmessage = changed;
    window.addEventListener('pagehide', freeze);
    window.addEventListener('pageshow', restore);
    document.addEventListener('visibilitychange', visibility);
    window.addEventListener('offline',offline);window.addEventListener('storage',storage);
    window.addEventListener('vaghty-read-rotation',rotated);window.addEventListener('barbers-notifications-refresh',hinted);
    window.addEventListener('focus', focus);
    const reachability = () => { if (siteOnline()) online(); };
    window.addEventListener(reachabilityEvent, reachability);
    window.addEventListener('online', online);
    window.addEventListener('barbers-session', changed);
    window.addEventListener('barbers-provider-revalidate', revalidate);
    return () => {
      gate.close();clearInterval(periodic);window.removeEventListener('offline',offline);window.removeEventListener('storage',storage);
      window.removeEventListener('vaghty-read-rotation',rotated);window.removeEventListener('barbers-notifications-refresh',hinted);
      channel?.close(); Object.values(sessions).forEach(session => session.reset());
      window.removeEventListener('pagehide', freeze);
      window.removeEventListener('pageshow', restore);
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener('focus', focus); window.removeEventListener(reachabilityEvent, reachability); window.removeEventListener('online', online);
      window.removeEventListener('barbers-session', changed);
      window.removeEventListener('barbers-provider-revalidate', revalidate);
    };
}
