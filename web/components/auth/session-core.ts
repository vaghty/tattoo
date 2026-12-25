import { siteOnline } from '@/lib/browser-request';
import { authClient } from '@/lib/api/auth';
import { changedSession, RequestError, type Options, type Realm } from '@/lib/api/client';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { createReadCache } from '@/lib/api/read-cache';
import { createOfflineViews, kindFor } from '@/lib/api/offline-views';
import { deviceBoundary } from '@/lib/api/session-fence';
import { today } from '@/lib/format';
import { hasPendingDraft } from '@/components/provider/use-leave-guard';
import { initial, type Snapshot } from './session-state';
export function createSessionCore(realm: Realm) {
  const views = createOfflineViews(realm, () => deviceBoundary(realm));
  const transport = authClient(realm, () => views.clear());
  const { bind: bindProfile, current: currentActor, authenticated: _directRotation, request: rawRequest, ...publicTransport } = transport;
  const cache = createReadCache();
  const listeners = new Set<() => void>();
  let state = initial, epoch = 0, checkedAt = 0;
  let checking: Promise<void> | null = null;
  let profileRead: AbortController | null = null;
  // Read once per unproven provider projection. Live pages never wait for offline data.
  function checkPreview(){
    if(views.needsAccess())void api.call('/v1/provider/subscription',{fresh:true}).catch(()=>{});
  }
  let loadingWorkspace: Promise<void> | null = null;
  const emit = (patch: Partial<Snapshot>) => { state = { ...state, ...patch }; listeners.forEach(fn => fn()); };
  function reset(status: Snapshot['status'] = 'unknown') {
    // Session boundaries discard just this realm's profile edits. A same-user
    // refresh, suspended tab or failed logout never enters this branch.
    if(status==='anonymous'||state.profile){
      const owned=realm==='provider'?/^draft:(provider:name|setup|studio|username|enroll):/:/^draft:customer:name:/;
      try{
        for(const key of Object.keys(sessionStorage))if(owned.test(key)||(realm==='provider'&&key.startsWith('vaghty:offer:v1:')))sessionStorage.removeItem(key);
      }catch{/* Storage may be disabled. Always finish resetting the session. */}
    }
    epoch++; checkedAt = 0; checking = null; loadingWorkspace = null;
    profileRead?.abort(); profileRead = null;
    transport.dispose(); cache.clear(); views.clear();
    emit({ ...initial, status, suspended: typeof document !== 'undefined' && document.hidden });
  }
  async function ensure(force = false) {
    if (checking && !force) return checking;
    if (!force && checkedAt && Date.now() - checkedAt < 30_000) return;
    const ownEpoch = epoch;
    profileRead?.abort();
    const read = new AbortController(); profileRead = read;
    const work = (async () => {
      try {
        const load = () => transport.call<AuthProfile>(`/v1/${realm}/profile`, { signal: read.signal, timeoutMs: 25000 });
        const profile = await load().catch(async error => {
          if (ownEpoch === epoch && !read.signal.aborted && error instanceof Error && error.name === 'AbortError') return load();
          if (error instanceof RequestError && error.code === 'network.unavailable' && siteOnline() && !document.hidden) {
            await new Promise(resolve => setTimeout(resolve, 350));
            if (ownEpoch === epoch && !read.signal.aborted && !document.hidden) return load();
          }
          throw error;
        });
        if (epoch !== ownEpoch || read.signal.aborted) return;
        // A different identity or membership must never inherit private reads/drafts.
        if (state.profile && (state.profile.id !== profile.id || JSON.stringify(state.profile.memberships) !== JSON.stringify(profile.memberships))) {
          reset();
        }
        // A valid login alone cannot reopen a suspended provider workspace.
        const path = '/v1/provider/workspace';
        let restored: Workspace | undefined;
        if (realm === 'provider' && state.workspace && (state.suspended || state.status === 'error') && !document.hidden) {
          const previous = state.workspace;
          restored = await transport.call<Workspace>(path, { signal: read.signal, timeoutMs: 25000 });
          if (epoch !== ownEpoch || read.signal.aborted) return;
          if (!restored?.id || restored.id !== previous.id || !restored.document) {
            views.clear();
            throw new Error('اطلاعات دفتر تغییر کرده است. دوباره وارد حساب شو.');
          }
          if (state.workspace !== previous && state.workspace && state.workspace.version > restored.version) {
            restored = state.workspace;
          }
          cache.put(path, restored);
        }
        bindProfile(profile);
        if (document.hidden) views.lock();
        else {
          views.bind(profile);
          if (restored && views.capture(views.ticket(path), path, restored)) checkPreview();
        }
        // A successful profile response proves connectivity even when the actor
        // is not eligible for an offline projection (for example no workspace).
        views.setUnreachable(false);
        checkedAt = Date.now();
        emit({ status: 'authenticated', profile, error: null, suspended: document.hidden, ...(restored ? { workspace: restored } : {}) });
      } catch (error) {
        if (epoch !== ownEpoch || read.signal.aborted || !(error instanceof Error) || error.name === 'AbortError') return;
        if (error instanceof RequestError && error.status === 401) { reset('anonymous'); checkedAt = Date.now(); }
        else {
          if (error instanceof RequestError && error.status === 403) {
            views.clear();
            cache.clear();
            loadingWorkspace = null;
            epoch++;
            emit({ workspace: null });
          }
          views.setUnreachable(error instanceof RequestError && error.status === 0);
          emit({ status: 'error', error, suspended: document.hidden });
        }
      }
    })();
    checking = work;
    try { await work; } finally { if (checking === work) checking = null; }
  }
  const api = {
    ...publicTransport,
    profileRead: (options:Pick<Options,'signal'|'timeoutMs'>={}) => rawRequest<AuthProfile>(`/v1/${realm}/profile`,options),
    commandScope: () => state.profile ? JSON.stringify([realm, epoch, state.profile.id, state.workspace?.id]) : '',
    logout: () => { views.clear(); return transport.logout(); },
    peek: <T>(key:string) => currentActor() ? cache.peek<T>(key) : null,
    invalidate: cache.clear,
    async call<T>(path: string, options: Options & { fresh?: boolean } = {}): Promise<T> {
      // The shared client is realm-bound, including cache keys.
      if (!path.startsWith(`/v1/${realm}/`)) throw new Error('Wrong session realm');
      if(!currentActor()){reset('anonymous');throw changedSession();}
      const { fresh, ...requestOptions } = options;
      const mutation = (options.method ?? 'GET') !== 'GET';
      const ownEpoch = epoch;
      const inbox = '/v1/' + realm + '/notifications';
      const marking = options.method === 'POST' && path === inbox + '/read';
      // A foreground delivery receipt is not a read or a domain mutation.
      const receipt = options.method === 'POST' && path === inbox + '/ack';
      const invalidate = () => { if (!receipt) marking ? cache.invalidateList(inbox) : cache.clear(); };
      if (mutation) {
        invalidate();
        if (!marking && !receipt) views.changed();
      }
      try {
        const load = async (): Promise<T> => {
          const issued = !mutation ? views.ticket(path) : null;
          const subscription = !mutation && path === '/v1/provider/subscription' ? views.subscriptionRead() : null;
          let owner: string | null = null;
          const withProof = issued && realm === 'customer' ? {...requestOptions, onReadOwner: (id: string|null) => {owner=id;}} : requestOptions;
          let result: T;
          try { result = await transport.call<T>(path, withProof); }
          catch (error) {
            if (!mutation && !options.signal?.aborted && ownEpoch === epoch && error instanceof Error && error.name === 'AbortError') result = await transport.call<T>(path, withProof);
            else throw error;
          }
          if(epoch!==ownEpoch||options.signal?.aborted)throw new DOMException('Session changed','AbortError');
          if(owner!==null&&owner!==state.profile?.id)throw changedSession();
          if (!document.hidden) {
            subscription?.(result);
            if (issued !== null && views.capture(issued, path, result, owner)) checkPreview();
          }
          return result;
        };
        if (mutation || options.signal) return await load();
        const result = await cache.read(path, load, fresh).catch(error=>{
          if (ownEpoch === epoch && error instanceof Error && error.name === 'AbortError') return cache.read(path, load, true);
          throw error;
        });
        if(epoch!==ownEpoch)throw new DOMException('Session changed','AbortError');
        if(!currentActor())throw changedSession();
        return result;
      } catch (error) {
        if (ownEpoch===epoch && error instanceof RequestError) {
          if(error.status===401)reset('anonymous'); else if(error.status===403){
            views.clear();
            if(realm==='provider' && /^provider\.(business|type|subscription)_required$/.test(error.code)){
              epoch++; cache.clear(); loadingWorkspace=null;
              emit({workspace:null,error});
            }
          }
          else if(error.status===0 && !mutation && kindFor(realm,path))views.setUnreachable(true);
        }
        throw error;
      } finally { if (mutation) invalidate(); }
    },
  };
  async function workspace(force = false) {
    if (loadingWorkspace) return loadingWorkspace;
    if (state.workspace && !force && cache.peek('/v1/provider/workspace')) return;
    if (state.status !== 'authenticated') return;
    const ownEpoch = epoch;
    let work!: Promise<void>;
    work = (async () => {
      try {
        const value = await api.call<Workspace>('/v1/provider/workspace', { fresh: force });
        if (epoch === ownEpoch && loadingWorkspace === work) emit({ workspace: value, error: null });
      } catch (error) {
        if (epoch === ownEpoch && loadingWorkspace === work && error instanceof Error && error.name !== 'AbortError') emit({ error });
      }
    })();
    loadingWorkspace = work;
    try { await work; } finally { if (loadingWorkspace === work) loadingWorkspace = null; }
  }
  return {
    api, ensure, workspace, reset, views,
    async refreshSeen(force:boolean) {
      if(document.hidden||!siteOnline()||!this.active())return;
      await ensure();
      if(document.hidden||!siteOnline()||state.suspended||state.status!=='authenticated'||hasPendingDraft())return;
      const owned=epoch;
      await Promise.allSettled(views.refreshPaths(force?4000:60000).map(async path=>{
        if(kindFor(realm,path)==='agenda' && path!=='/v1/provider/home?date='+today())return;
        // An independent read bypasses the generic raw-response TTL cache.
        const result=await api.call<Workspace>(path,{fresh:true,signal:new AbortController().signal});
        if(path==='/v1/provider/workspace' && owned===epoch && !hasPendingDraft() && !document.hidden && !state.suspended && state.workspace && result.id===state.workspace.id && result.version>state.workspace.version)emit({workspace:result});
      }));
    },
    getSnapshot: () => state,
    subscribe: (fn: () => void) => { listeners.add(fn); return () => { listeners.delete(fn); }; },
    setWorkspace: (value: Workspace) => { cache.put('/v1/provider/workspace', value); emit({ workspace: value }); },
    setProfile: (profile: AuthProfile) => {
      if(state.profile && (state.profile.id!==profile.id||JSON.stringify(state.profile.memberships)!==JSON.stringify(profile.memberships)))reset();
      bindProfile(profile);
      if(!document.hidden)views.bind(profile);else views.lock();
      checkedAt = Date.now(); emit({ profile, status: 'authenticated', error: null }); },
    suspend: () => { profileRead?.abort(); views.lock(); emit({ suspended: true }); },
    resume: async () => {
      views.lock();
      emit({ suspended: true });
      loadingWorkspace = null;
      cache.clear();
      await ensure(true);
      if (realm === 'provider' && !state.workspace && !state.suspended && !state.error) await workspace(true);
    },
    // A duplicate local/broadcast event must not cancel an in-flight login
    // check and then mistake that session for an unused realm.
    active: () => state.status !== 'unknown' || checking !== null,
  };
}
