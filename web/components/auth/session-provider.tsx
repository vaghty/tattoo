"use client";

import { siteOnline, reachabilityEvent } from '@/lib/browser-request';
import { createContext, useContext, useEffect, useState, useSyncExternalStore } from 'react';
import { authClient } from '@/lib/api/auth';
import { RequestError, type Options, type Realm } from '@/lib/api/client';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { createReadCache } from '@/lib/api/read-cache';

type Snapshot = {
  status: 'unknown' | 'authenticated' | 'anonymous' | 'error';
  profile: AuthProfile | null;
  workspace: Workspace | null;
  error: Error | null;
  suspended: boolean;
};
const initial: Snapshot = { status: 'unknown', profile: null, workspace: null, error: null, suspended: false };

function createSession(realm: Realm) {
  const transport = authClient(realm);
  const cache = createReadCache();
  const listeners = new Set<() => void>();
  let state = initial, epoch = 0, checkedAt = 0;
  let checking: Promise<void> | null = null;
  let profileRead: AbortController | null = null;
  let loadingWorkspace: Promise<void> | null = null;
  const emit = (patch: Partial<Snapshot>) => { state = { ...state, ...patch }; listeners.forEach(fn => fn()); };
  function reset(status: Snapshot['status'] = 'unknown') {
    epoch++; checkedAt = 0; checking = null; loadingWorkspace = null;
    profileRead?.abort(); profileRead = null;
    transport.dispose(); cache.clear();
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
        checkedAt = Date.now();
        emit({ status: 'authenticated', profile, error: null, suspended: document.hidden });
      } catch (error) {
        if (epoch !== ownEpoch || read.signal.aborted || !(error instanceof Error) || error.name === 'AbortError') return;
        if (error instanceof RequestError && error.status === 401) { reset('anonymous'); checkedAt = Date.now(); }
        else emit({ status: 'error', error, suspended: document.hidden });
      }
    })();
    checking = work;
    try { await work; } finally { if (checking === work) checking = null; }
  }
  const api = {
    ...transport,
    peek: cache.peek,
    invalidate: cache.clear,
    async call<T>(path: string, options: Options & { fresh?: boolean } = {}): Promise<T> {
      // The shared client is realm-bound, including cache keys.
      if (!path.startsWith(`/v1/${realm}/`)) throw new Error('Wrong session realm');
      const { fresh, ...requestOptions } = options;
      const mutation = (options.method ?? 'GET') !== 'GET';
      const ownEpoch = epoch;
      if (mutation) cache.clear();
      try {
        const load = async (): Promise<T> => {
          try { return await transport.call<T>(path, requestOptions); }
          catch (error) {
            // A concurrent mutation invalidates transport reads. Repeat GET only;
            // commands keep their original idempotency and unknown-outcome rules.
            if (!mutation && !options.signal?.aborted && ownEpoch === epoch && error instanceof Error && error.name === 'AbortError') return transport.call<T>(path, requestOptions);
            throw error;
          }
        };
        if (mutation || options.signal) return await load();
        try { return await cache.read(path, load, fresh); }
        catch (error) {
          if (ownEpoch === epoch && error instanceof Error && error.name === 'AbortError') return await cache.read(path, load, true);
          throw error;
        }
      } catch (error) {
        if (ownEpoch === epoch && error instanceof RequestError && error.status === 401) reset('anonymous');
        throw error;
      } finally { if (mutation) cache.clear(); }
    },
  };
  async function workspace(force = false) {
    if (loadingWorkspace) return loadingWorkspace;
    if (state.workspace && !force && cache.peek('/v1/provider/workspace')) return;
    if (state.status !== 'authenticated') return;
    const ownEpoch = epoch;
    const work = (async () => {
      try {
        const value = await api.call<Workspace>('/v1/provider/workspace', { fresh: force });
        if (epoch === ownEpoch) emit({ workspace: value, error: null });
      } catch (error) {
        if (epoch === ownEpoch && error instanceof Error && error.name !== 'AbortError') emit({ error });
      }
    })();
    loadingWorkspace = work;
    try { await work; } finally { if (loadingWorkspace === work) loadingWorkspace = null; }
  }
  return {
    api, ensure, workspace, reset,
    getSnapshot: () => state,
    subscribe: (fn: () => void) => { listeners.add(fn); return () => { listeners.delete(fn); }; },
    setWorkspace: (value: Workspace) => { cache.put('/v1/provider/workspace', value); emit({ workspace: value }); },
    setProfile: (profile: AuthProfile) => { checkedAt = Date.now(); emit({ profile, status: 'authenticated', error: null }); },
    suspend: () => { emit({ suspended: true }); },
    resume: async () => { emit({ suspended: true }); cache.clear(); await ensure(true); if (state.workspace) await workspace(); },
    // A duplicate local/broadcast event must not cancel an in-flight login
    // check and then mistake that session for an unused realm.
    active: () => state.status !== 'unknown' || checking !== null,
  };
}

export type Session = ReturnType<typeof createSession>;
export type SessionAPI = Session['api'];
const Sessions = createContext<Record<Realm, Session> | null>(null);

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const [sessions] = useState(() => ({ provider: createSession('provider'), customer: createSession('customer') }));
  useEffect(() => {
    const visibility = () => {
      document.body.toggleAttribute('data-private-hidden', document.hidden);
      for (const session of Object.values(sessions)) {
        if (!session.active()) continue;
        if (document.hidden) session.suspend();
        else void session.resume();
      }
    };
    const focus = () => { if (!document.hidden) for (const session of Object.values(sessions)) if (session.active()) void session.ensure(); };
    const online = () => { if (!document.hidden) for (const session of Object.values(sessions)) if (session.active()) void session.resume(); };
    const changed = (event: Event | MessageEvent) => {
      const detail = event instanceof MessageEvent ? event.data : (event as CustomEvent<{realm?:Realm;revalidate?:boolean}>).detail;
      const realm = detail?.realm;
      const realms: Realm[] = realm === 'provider' || realm === 'customer' ? [realm] : ['provider', 'customer'];
      for (const key of realms) {
        const session = sessions[key], active = session.active();
        if (detail?.revalidate) {
          // Same-account OTP renewal preserves drafts while private content is
          // hidden. ensure still resets everything if identity/membership changes.
          session.suspend();session.api.invalidate();
        } else session.reset();
        if (active) void session.ensure(true);
      }
    };
    const revalidate = () => { sessions.provider.suspend(); sessions.provider.api.invalidate(); void sessions.provider.ensure(true); };
    const channel = 'BroadcastChannel' in window ? new BroadcastChannel('barbers-session') : null;
    if (channel) channel.onmessage = changed;
    document.addEventListener('visibilitychange', visibility);
    window.addEventListener('focus', focus);
    const reachability = () => { if (siteOnline()) online(); };
    window.addEventListener(reachabilityEvent, reachability);
    window.addEventListener('online', online);
    window.addEventListener('barbers-session', changed);
    window.addEventListener('barbers-provider-revalidate', revalidate);
    return () => {
      channel?.close(); Object.values(sessions).forEach(session => session.reset());
      document.removeEventListener('visibilitychange', visibility);
      window.removeEventListener('focus', focus); window.removeEventListener(reachabilityEvent, reachability); window.removeEventListener('online', online);
      window.removeEventListener('barbers-session', changed);
      window.removeEventListener('barbers-provider-revalidate', revalidate);
    };
  }, [sessions]);
  return <Sessions.Provider value={sessions}>{children}</Sessions.Provider>;
}

export function useSession(realm: Realm) {
  const sessions = useContext(Sessions);
  if (!sessions) throw new Error('SessionProvider is required');
  const session = sessions[realm];
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, () => initial);
  return { session, ...state };
}
