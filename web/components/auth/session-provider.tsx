"use client";
import { createContext, useContext, useEffect, useState, useSyncExternalStore } from 'react';
import type { Realm } from '@/lib/api/client';
import { initial } from './session-state';
import { createSession } from './lazy-session';
export type Session = ReturnType<typeof createSession>;
export type SessionAPI = Session['api'];
const Sessions = createContext<Record<Realm,Session>|null>(null);
function sessionGroup(){
 let generation=0,pending:Promise<void>|null=null,dispose:(()=>void)|null=null;
 function connect():Promise<void>{if(!pending){const owned=generation;const task=import('./session-events').then(({attachEvents})=>{
  if(owned!==generation)throw new DOMException('Session group closed','AbortError');dispose=attachEvents(sessions);
 });pending=task;void task.catch(()=>{if(pending===task)pending=null})}return pending}
 const sessions={provider:createSession('provider',connect),customer:createSession('customer',connect)};
 return {sessions,connect,close(){generation++;pending=null;dispose?.();dispose=null}};
}
export function SessionProvider({children}:{children:React.ReactNode}){
 const [group]=useState(sessionGroup);
 useEffect(()=>{void group.connect().catch(()=>{});return group.close},[group]);
 return <Sessions.Provider value={group.sessions}>{children}</Sessions.Provider>;
}
export function useSession(realm: Realm) {
  const sessions = useContext(Sessions);
  if (!sessions) throw new Error('SessionProvider is required');
  const session = sessions[realm];
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot, () => initial);
  return { session, ...state };
}
