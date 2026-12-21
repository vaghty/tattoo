import type { Realm, Options } from '@/lib/api/client';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import type { SafeViews } from '@/lib/api/offline-views';
import type { createSessionCore } from './session-core';
import { initial, type Snapshot } from './session-state';
type Core=ReturnType<typeof createSessionCore>;
const empty:SafeViews={};
const stale=()=>new DOMException('Session changed before read','AbortError');
// Keep private helpers out of first paint. Never hold a command waiting for a chunk.
export function createSession(realm:Realm,guardsReady:()=>Promise<void>){
 let core:Core|null=null, loading:Promise<Core>|null=null,epoch=0,before=initial,offline=false,revision=0,interested=false;
 const listeners=new Set<()=>void>(),viewListeners=new Set<()=>void>();
 const emit=()=>listeners.forEach(f=>f()),change=()=>{revision++;viewListeners.forEach(f=>f())};
 function load():Promise<Core>{if(core)return Promise.resolve(core);if(!loading)loading=Promise.all([import('./session-core'),guardsReady()]).then(([{createSessionCore}])=>{
  const s=createSessionCore(realm);core=s;if(before.status!=='unknown')s.reset(before.status);if(before.suspended)s.suspend();s.views.setUnreachable(offline);
  s.subscribe(emit);s.views.subscribe(change);emit();change();return s;
 }).catch(e=>{loading=null;offline=true;change();before={...before,status:'error',error:new Error('برای بازکردن این بخش یک‌بار به اینترنت وصل شو.')};emit();throw e});return loading}
 function act<T>(fn:(s:Core)=>Promise<T>,write=false){if(core)return fn(core);if(write)return Promise.reject(stale());const owned=epoch;return load().then(s=>{if(owned!==epoch)throw stale();return fn(s)})}
 const api:Core['api']={
  commandScope:()=>core?.api.commandScope()??'',
  request:<T>(path:string,o:Options={})=>act(s=>s.api.request<T>(path,o),(o.method??'GET')!=='GET'),
  authenticated:<T>(path:string,o:Options,rotate:()=>Promise<string>)=>act(s=>s.api.authenticated<T>(path,o,rotate),(o.method??'GET')!=='GET'),
  call:<T>(path:string,o:Options&{fresh?:boolean}={})=>act(s=>s.api.call<T>(path,o),(o.method??'GET')!=='GET'),
  profile:()=>act(s=>s.api.profile()),save:(n,v)=>act(s=>s.api.save(n,v),true),logout:()=>act(s=>s.api.logout(),true),
  dispose:()=>{epoch++;core?.api.dispose()},peek:<T>(p:string)=>core?.api.peek<T>(p)??null,invalidate:()=>{core?.api.invalidate()}
 };
 return {api,
  ensure(force=false){interested=true;return act(s=>s.ensure(force)).catch(()=>{})},
  workspace(force=false){return act(s=>s.workspace(force)).catch(()=>{})},
  reset(status:Snapshot['status']='unknown'){epoch++;if(core)core.reset(status);else{before={...initial,status};emit();change()}},
  setWorkspace(v:Workspace){core?.setWorkspace(v)},setProfile(v:AuthProfile){core?.setProfile(v)},resume(){interested=true;return act(s=>s.resume()).catch(()=>{})},
  suspend(){epoch++;if(core)core.suspend();else{before={...before,suspended:true};emit()}},
  refreshSeen(f:boolean){return core?.refreshSeen(f)??Promise.resolve()},active(){return core?.active()??(interested||before.status!=='unknown')},
  getSnapshot:()=>core?.getSnapshot()??before,subscribe(fn:()=>void){listeners.add(fn);return()=>{listeners.delete(fn)}},
  views:{getVersion:()=>revision,subscribe(fn:()=>void){viewListeners.add(fn);return()=>{viewListeners.delete(fn)}},
   read:()=>core?.views.read()??empty,until:()=>core?.views.until()??0,clear(){core?.views.clear()},
   readable:()=>core?.views.readable()??false,isUnreachable:()=>core?.views.isUnreachable()??offline,
   setUnreachable(v:boolean){offline=v;if(core)core.views.setUnreachable(v);else change()}}
 };
}
